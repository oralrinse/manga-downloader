PASS 11。
FAIL 1。
NOT-TESTED 1；NOT-TESTED (unsafe) 0。
最差发现 1：`attrib +R` 目录仍可写，未达到案例预期，但这是 Windows 属性语义，不足以判为产品缺陷。
最差发现 2：真实 Ctrl+C 中断流程未验证，临时文件和重跑行为仍是覆盖缺口。
最差发现 3：Guya 的真实全白漫画页会被 `uniform-colour placeholder image` 检查拒绝，可能造成合法章节无法下载。
长路径、中文路径、emoji 文件名、重复文件版本化均通过。
删除后的 resume 会重下；截断包会隔离为 `.corrupt` 后重下。
校验器正确拒绝截断、伪 ZIP 和空 CBZ；双章 bundle 通过。
最先修复：让图像占位检测允许经适配器确认的合法全白页，或提供明确、窄范围的选择性覆盖开关。
