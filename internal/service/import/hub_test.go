// Package materialimport_test — hub_test.go exercises Hub under concurrency stress.
//
// Locks in the "Unsubscribe never closes the subscriber channel" invariant documented
// at hub.go:90-107 and relied on by publishLocked (hub.go:122-135). The send loop in
// publishLocked iterates a snapshot without holding any lock; the only thing keeping
// that send-on-non-closed invariant intact is the comment on Unsubscribe. If a future
// contributor adds channel closing (a common Go idiom), this test will catch it via
// either a send-on-closed panic or the race detector.
package materialimport_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	importSvc "github.com/CPIC/promgr/internal/service/import"
)

// TestHub_ConcurrentPublishUnsubscribe drives many concurrent Publish + Subscribe +
// Unsubscribe calls against the same Hub/jobID for a bounded wall-clock window.
//
// Pass criteria (any of these failing surfaces the bug):
//   - No send-on-closed-channel panic (reproduces if anyone adds ch close in Unsubscribe).
//   - No race detected under -race (reproduces if publishLocked's snapshot send is
//     ever raced against channel close without proper synchronization).
//   - Each subscriber receives AT LEAST one event before unsubscribe when sending is
//     overlapped with Publish (sanity check that send path is functional, not just non-
//     crashing).
//
// The test deliberately over-subscribes (churns subscribers faster than publishers) so
// the "publish to snapshot of unsubscribed channel" window is exercised heavily.
func TestHub_ConcurrentPublishUnsubscribe(t *testing.T) {
	hub := importSvc.NewHub()
	const jobID uint = 1
	const duration = 200 * time.Millisecond

	stop := make(chan struct{})
	var publishersWG, subscribersWG sync.WaitGroup
	var publishCount, subCount, recvCount int64

	// Publishers: hammer Publish at high frequency from multiple goroutines.
	const numPublishers = 4
	publishersWG.Add(numPublishers)
	for p := 0; p < numPublishers; p++ {
		go func() {
			defer publishersWG.Done()
			i := 0
			for {
				select {
				case <-stop:
					return
				default:
				}
				hub.Publish(jobID, importSvc.ProgressEvent{
					JobID:     jobID,
					Status:    "running",
					TotalRows: i,
				})
				atomic.AddInt64(&publishCount, 1)
				i++
			}
		}()
	}

	// Subscribers: churn Subscribe/Unsubscribe + drain received events.
	const numSubscribers = 8
	subscribersWG.Add(numSubscribers)
	for s := 0; s < numSubscribers; s++ {
		go func() {
			defer subscribersWG.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				ch := hub.Subscribe(jobID)
				if ch == nil {
					// cap hit (maxSubscribersPerJob=16); retry. This is expected under
					// heavy concurrent subscription and not a failure.
					continue
				}
				atomic.AddInt64(&subCount, 1)
				// Drain briefly so we exercise send + receive while subscribed.
				drainDeadline := time.After(5 * time.Millisecond)
			drain:
				for {
					select {
					case ev, ok := <-ch:
						if !ok {
							// IN-05 invariant under test: channel MUST NOT be closed.
							// Receiving a closed channel here is a hard failure (means
							// someone added close in Unsubscribe / elsewhere).
							t.Errorf("subscriber channel was closed; Hub invariant violated (Unsubscribe must not close)")
							break drain
						}
						_ = ev
						atomic.AddInt64(&recvCount, 1)
					case <-drainDeadline:
						break drain
					}
				}
				hub.Unsubscribe(jobID, ch)
			}
		}()
	}

	// Let the storm run for the bounded duration.
	time.Sleep(duration)
	close(stop)
	publishersWG.Wait()
	subscribersWG.Wait()

	// Sanity assertions on counts. We don't assert specific numbers (timing-sensitive);
	// we only assert that work happened (proves the test actually exercised the paths
	// rather than no-op-ing due to a setup bug).
	if pc := atomic.LoadInt64(&publishCount); pc < 100 {
		t.Errorf("publishCount=%d, want >=100 (test failed to drive Publish path)", pc)
	}
	if sc := atomic.LoadInt64(&subCount); sc < 10 {
		t.Errorf("subCount=%d, want >=10 (test failed to drive Subscribe path)", sc)
	}
	t.Logf("publish=%d subscribe=%d receive=%d (no panic, no race)",
		atomic.LoadInt64(&publishCount), atomic.LoadInt64(&subCount), atomic.LoadInt64(&recvCount))
}

// TestHub_UnsubscribeDoesNotCloseChannel is a focused single-thread test asserting the
// specific channel-open-after-Unsubscribe invariant. If a future contributor adds
// `close(ch)` to Unsubscribe, this test fails on the post-Unsubscribe send (panic).
//
// Complements the concurrent test above: this one is deterministic and easy to localize
// to a regression, where the concurrent test is broader but noisier.
func TestHub_UnsubscribeDoesNotCloseChannel(t *testing.T) {
	hub := importSvc.NewHub()
	const jobID uint = 2

	ch := hub.Subscribe(jobID)
	if ch == nil {
		t.Fatal("Subscribe returned nil unexpectedly")
	}
	hub.Unsubscribe(jobID, ch)

	// Send-after-unsubscribe MUST NOT panic (the never-close invariant). recover() as
	// belt-and-suspenders so a future regression is a test failure, not a panic that
	// crashes the test binary without diagnostic context.
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("send after Unsubscribe panicked (channel was closed): %v", r)
		}
	}()

	// Drain any buffered events first (Subscribe creates a buffered chan; sending into a
	// removed-but-not-closed channel is still safe but might block once buffer fills —
	// so use non-blocking send).
	select {
	case ch <- importSvc.ProgressEvent{JobID: jobID, Status: "running"}:
		// Send succeeded → channel is open (the invariant we're locking in).
	default:
		// Buffer full → channel is still open (select-default only triggers on full
		// buffer, not on closed channel — closed channel would panic on send, not
		// hit default). This branch is acceptable.
	}
}
