// useBlockReasons composable（02-02 Task 1）。
//
// 复用 api/board.ts 的 BlockReasonLabels（与后端 block_reasons.go const + 中文映射对齐），
// 暴露给 BoardTaskBlockDialog 的 el-select 用。
import { BlockReasonLabels, type BlockReason } from '@/api/board'

interface SelectOption {
  value: BlockReason
  label: string
}

export function useBlockReasons() {
  const options: SelectOption[] = Object.entries(BlockReasonLabels).map(([value, label]) => ({
    value: value as BlockReason,
    label
  }))
  return {
    labels: BlockReasonLabels,
    options
  }
}
