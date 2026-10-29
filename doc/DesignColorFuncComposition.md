# ColorFunc 像素合成正确性

## 范围与契约

scanFT 将扫描覆盖率与源颜色合成到预乘 `image.RGBA`。遵循 Go `image/color`：
`Color.RGBA()` 返回 R、G、B、A 的 16 位预乘分量。
`draw.Src` 和 `draw.Over` 都必须保持通道顺序；alpha 和覆盖率分别参与既有公式。

`RGBAColFuncPainter.Paint` 的 `draw.Src` 分支曾以 `rcr, rcb, rcg, rca` 接收 `RGBA()`，
从而交换绿色与蓝色。修复仅纠正接收变量顺序，不改变扫描、覆盖率或合成算法。

这不是 SVG 颜色解析错误，也不是所有渲染都受影响：纯色 Painter 及 ColorFunc 的
`draw.Over` 分支没有该处错误。不能通过修改 SVG 颜色、在使用方交换通道进行补偿。

## 回归验证

`painter_test.go / TestColorFuncComposition` 覆盖：

- `draw.Src` / `draw.Over`，覆盖率 0、128/255、1。
- 具有不同 R/G/B 分量、随坐标变化的半透明 `color.NRGBA`，及已有半透明背景。
- 非零图像原点和具有父图 Stride 的子图。
- 通过 `ScannerFT.SetColor(rasterx.ColorFunc(...))` 配置，检查迁移后命名类型能被正确识别。
- 使用标准库 `draw.DrawMask` 独立计算逐像素预期，精确比较全部 RGBA 分量。

旧实现中，Src 的 `(4,7)` 为 `{18 37 111 192}`，预期 `{18 111 37 192}`；修复后所有用例通过。
新测试仅使用内存，不写入图片。

## 模块与上游

`main` 使用 `github.com/golang-gui/scanFT`，并统一引用 `github.com/golang-gui/rasterx`。
module/import 迁移与通道修复应独立提交。上游 PR 从 `master` 创建分支，保留上游路径，
再移植修复和测试、重新验证。

首次发行的 `go.mod` 固定使用 rasterx `v0.1.0`，`go.sum` 保存发布模块的校验和。
依赖提交尚未推送时，使用仓库外的临时工作区解析本地三库；不把临时 replace 提交为发布方案。
推送顺序为 rasterx -> scanFT -> oksvg，确保消费方可以解析所引用的提交。
首版使用 `v0.1.0` 标签；GOUI 的依赖升级另按用户指令执行。

## 状态

- [x] 旧问题复现与精确通道修正。
- [x] 全量测试与 race 检查。
- [x] `CGO_ENABLED=0` Windows amd64、Linux arm64、macOS arm64 测试目标编译。
- [x] 模块迁移、修复分别提交，并固定 rasterx 提交版本。
- [ ] 准备上游 PR 分支并重新验证。
- [x] 首版发行依赖固定为 rasterx `v0.1.0`，不含临时 replace。

全量测试在 Linux amd64 的仓库外源码副本执行，避免旧测试输出 PNG 到工作区。
交叉编译不代表其他平台已执行原生运行验收；本轮没有增加原生依赖。
