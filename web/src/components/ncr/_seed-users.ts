// Shared seed-user options for the D-step forms (D1/D5/D7) that need a user
// picker. Phase 1 seeds exactly these 4 users; web/src/api/users.ts was rolled
// back (Fix 3.4), so each form had hardcoded the same 4 rows. Phase 5 code-review
// IN-02: single source of truth here.
//
// **不引** Vue / axios / Pinia — pure data module, Node-loadable.

export interface SeedUser {
  id: number
  label: string
}

export const SEED_USERS: SeedUser[] = [
  { id: 1, label: '系统管理员 admin' },
  { id: 2, label: '测试工程师一 tester1' },
  { id: 3, label: '测试工程师二 tester2' },
  { id: 4, label: '只读观察者 viewer' },
]
