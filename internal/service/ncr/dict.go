package ncr

// dict.go 是 [Fix 3.3] NCR 端点所需的字典查询封装。
//
// 决策：字典查询放在 ncr 包而非 internal/service/dict/。原因：
//   - Phase 3 service/dict 仅包含引用 model.DictTestCategory 的未完成测试文件，
//     不是稳定 API；
//   - NCR 端点仅消费 DictDefectCategory，划在 ncr 包内更稳定。
//
// 真正的查询实现见 service.go 的 ListDefectCategories。