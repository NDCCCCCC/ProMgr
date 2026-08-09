// Package materialimport 承载物料 Excel 导入的业务用例层（Phase 6 06-03a 完整实装）。
//
// 包名说明：directory 是 `internal/service/import/` 但 Go 关键字 `import` 不能做包名，
// 所以本包命名 `materialimport`，外部引用统一用 alias `importSvc`（与 main.go / api.go 一致）。
//
// 不变量：本包不得 import gin/net/http（架构不变量 #4，scripts/check_layering.sh 守卫）。
package materialimport

import (
	"sync"
	"time"
)

// ============================================================
// ProgressEvent —— SSE 推送给前端的事件载荷（JSON 序列化走 wire）
// ============================================================

// ProgressEvent 是导入任务的单条进度事件。
//
// 字段命名走 snake_case JSON tag，与前端 import.ts 的 ProgressEvent 类型一一对应。
// Status 取值：running / completed / failed / cancelled。
type ProgressEvent struct {
	JobID         uint   `json:"job_id"`
	Status        string `json:"status"`
	TotalRows     int    `json:"total_rows"`
	ProcessedRows int    `json:"processed_rows"`
	FailedRows    int    `json:"failed_rows"`
	Timestamp     string `json:"timestamp"` // RFC3339；handler 不重排，直接 sse Send
}

// newProgressEvent 构造一条带当前时间戳的 ProgressEvent。
func newProgressEvent(jobID uint, status string, total, processed, failed int) ProgressEvent {
	return ProgressEvent{
		JobID:         jobID,
		Status:        status,
		TotalRows:     total,
		ProcessedRows: processed,
		FailedRows:    failed,
		Timestamp:     time.Now().UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
}

// ============================================================
// Hub —— SSE pub/sub 中心（in-memory）
// ============================================================

// Hub 是 SSE 进度事件的 pub/sub 中心（service 层）。
//
// 设计（RESEARCH §Pattern 6 + T-06-03a-1 mitigation）：
//   - subs map[jobID][]chan ProgressEvent：每任务可有多个订阅者（多浏览器 tab）
//   - 每订阅者 buffered chan cap=64：吸收短时背压，避免 Publish 阻塞
//   - maxSubscribersPerJob=16：防 DoS（攻击者开 1M 个 EventSource 拖死 hub）
//   - Publish 用 select { case ch <- ev: default: } drop 策略：慢订阅者丢事件保命
//   - 不 close 订阅 channel（避免 Publish 与 Unsubscribe 并发 panic；让 GC 回收）
//
// **本 hub 是 service 层组件**：只持有 channel 与 mutex，不感知 gin/http。
// handler/import.go 负责 Subscribe → 写 SSE → Unsubscribe（用 defer）。
type Hub struct {
	mu   sync.RWMutex
	subs map[uint][]chan ProgressEvent
}

// 单订阅 channel 缓冲（吸收 SSE 客户端短时背压，避免 Publish 阻塞）。
const subscriberBuffer = 64

// 单任务订阅者上限（T-06-03a-1 mitigation：防 DoS，单 jobID 最多 16 个 EventSource）。
const maxSubscribersPerJob = 16

// NewHub 构造 Hub。06-01b 调用此函数装配 ImportHub 字段；06-03a 实装真实业务方法时
// 不再回头改 main.go / api.go。
func NewHub() *Hub {
	return &Hub{subs: make(map[uint][]chan ProgressEvent)}
}

// Subscribe 为 jobID 注册一个订阅 channel。调用方 MUST defer Unsubscribe(jobID, ch)。
//
// 返回 nil 表示订阅上限已到（T-06-03a-1 mitigation：拒绝第 17 个订阅者）。
// handler 收到 nil 应返 503 Service Unavailable（不是 404 / 403）。
func (h *Hub) Subscribe(jobID uint) chan ProgressEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.subs[jobID]) >= maxSubscribersPerJob {
		return nil
	}
	ch := make(chan ProgressEvent, subscriberBuffer)
	h.subs[jobID] = append(h.subs[jobID], ch)
	return ch
}

// Unsubscribe 注销订阅 channel。重复调用安全（幂等）。
//
// 注意：不 close channel —— Publish 持 snapshot 期间可能与 close 并发，导致 send-on-closed panic。
// 让 GC 在最后一个引用消失时回收 channel（订阅者退出后 channel 不可达）。
func (h *Hub) Unsubscribe(jobID uint, ch chan ProgressEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	subs := h.subs[jobID]
	for i, sub := range subs {
		if sub == ch {
			h.subs[jobID] = append(subs[:i], subs[i+1:]...)
			break
		}
	}
	if len(h.subs[jobID]) == 0 {
		delete(h.subs, jobID)
	}
}

// Publish 向 jobID 的全部订阅者广播事件。
//
// 慢订阅者策略（T-06-03a-1 mitigation）：buffered channel 已满 → drop 该事件保命。
// 选择 drop 而非阻塞，是为了让 import 主流程不被某个慢浏览器 tab 拖死；
// 前端漏一两个 progress 事件不影响最终 done 事件交付（done 是最终态，必然带 status）。
//
// **06-03a RED stub**：本方法是 no-op，TestHub_PublishSubscribe 因此失败（fail-fast RED gate）。
// GREEN 阶段实装真实广播逻辑。
func (h *Hub) Publish(jobID uint, ev ProgressEvent) {
	// RED stub —— 故意不广播。
	_ = jobID
	_ = ev
}

// publishLocked 是 Publish 的真实实现（GREEN 阶段从 Publish 调用）。
//
// snapshot 防御：复制一份订阅者切片后再解锁，避免 send 期间 Unsubscribe 并发修改切片。
// 不防御 send-on-closed：本包约定 Unsubscribe 不 close channel。
func (h *Hub) publishLocked(jobID uint, ev ProgressEvent) {
	h.mu.RLock()
	original := h.subs[jobID]
	snapshot := make([]chan ProgressEvent, len(original))
	copy(snapshot, original)
	h.mu.RUnlock()
	for _, ch := range snapshot {
		select {
		case ch <- ev:
		default:
			// drop on slow subscriber (T-06-03a-1 mitigation)
		}
	}
}
