// Package webapi 提供 DLVO 核算的薄 HTTP 层。
//
// 它只负责：解析请求、调用 internal/phys 与 internal/barrier 的求解
// 函数、把结果或错误序列化成 JSON。所有求解逻辑都在被调用的包中，
// 本包不重复任何公式。
//
// 路由：
//
//	POST /api/v         单间距核算 → V_el、V_vdW、V
//	POST /api/curve     间距扫描 → V(h) 曲线 + 势垒
//	POST /api/check     交叉规则自查
//	GET  /api/examples  列出 example/ 下的算例
//	GET  /api/example   返回某个算例的 JSON
//	GET  /api/model     返回模型与单位约定说明
//	GET  /api/health    存活检查
//	GET  /api/version   版本信息
//	GET  /              提供 web/ 静态页面
//
// 非法输入统一返回 4xx + {"ok":false,"error":"..."}，错误文案来自
// 求解层的 ValidationError，前端与 CLI 都能原样展示。
package webapi
