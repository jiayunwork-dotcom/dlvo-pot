// Command dlvo-pot 是胶体双球 DLVO 相互作用核算服务与命令行入口。
//
// 用户给出粒径半径、表面电位、Hamaker 常数、离子强度与表面间距，
// 程序给出静电排斥（HHF）、范德华吸引（−A R/(12h)）与总势能 V(h)，
// 并在间距网格上标出势垒或凝聚倾向。
//
// 用法：
//
//	dlvo-pot -http :8080                启动 Web 服务（/api/* + web/）
//	dlvo-pot curve example/latex-1mM.json  命令行核算曲线并打印势垒
//	dlvo-pot check example/latex-1mM.json  交叉规则自查
//	dlvo-pot version / help
//
// 求解逻辑都在 internal/ 包中，本文件只做参数接线与进程启动。
// 所有错误写入 stderr 并以非零退出码结束。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"dlvo-pot/internal/barrier"
	"dlvo-pot/internal/cross"
	"dlvo-pot/internal/phys"
	"dlvo-pot/internal/webapi"
)

// version 是程序版本号。
const version = "1.0.0"

// usageText 是帮助文本。
const usageText = `dlvo-pot —— 胶体双球 DLVO 相互作用核算（静电排斥 + 范德华吸引 + 势垒）

用法:
  dlvo-pot -http :8080                启动 Web 服务（/api/* + web/）
  dlvo-pot v <算例.json> <h_nm>        单间距核算 V_el、V_vdW、V
  dlvo-pot curve <算例.json> [--points N] [--log]   核算 V(h) 曲线并打印势垒
  dlvo-pot check <算例.json>           交叉规则自查（I 升 / A 加大 / R 加倍）
  dlvo-pot version                     打印版本
  dlvo-pot help                        显示本帮助

算例示例:
  dlvo-pot curve example/latex-1mM.json

算例 JSON 格式（example/*.json）:
  {
    "name": "latex-1mM",
    "description": "…",
    "params": {
      "radius_nm": 50,        # 粒径半径，nm
      "psi_v": 0.05,          # 表面电位，V
      "hamaker_j": 1e-20,     # Hamaker 常数，J
      "ionic_molar": 0.001,   # 离子强度，mol/L
      "temperature_k": 298.15 # 温度，K（可选）
    }
  }

说明:
  所有势能以焦耳（J）计，kT 倍数单独声明。h≤0、R≤0、I≤0、A≤0、
  h 小于最小截断 0.3 nm 一律报错并以非零退出码结束。
`

// main 解析 -http 或子命令后接线。
func main() {
	httpAddr := flag.String("http", "", "HTTP 监听地址，如 :8080")
	flag.Parse()

	args := flag.Args()
	if *httpAddr != "" {
		runServer(*httpAddr)
		return
	}
	if len(args) == 0 {
		fail("缺少子命令，运行 dlvo-pot help 查看用法")
	}
	switch args[0] {
	case "v":
		if len(args) < 3 {
			fail("v 需要一个算例文件与一个间距参数（nm）")
		}
		runV(args[1], args[2])
	case "curve":
		if len(args) < 2 {
			fail("curve 需要一个算例文件参数")
		}
		runCurve(args[1:])
	case "check":
		if len(args) < 2 {
			fail("check 需要一个算例文件参数")
		}
		runCheck(args[1])
	case "version", "-v", "--version":
		fmt.Printf("dlvo-pot %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("未知子命令 %q，运行 dlvo-pot help 查看用法", args[0])
	}
}

// runServer 启动 HTTP 服务并阻塞等待信号。
func runServer(addr string) {
	handler, err := webapi.NewServer(".")
	if err != nil {
		fail("启动失败: %v", err)
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Printf("dlvo-pot %s 已启动，监听 %s\n", version, addr)
	fmt.Printf("  API:  POST /api/v、POST /api/curve、POST /api/check\n")
	fmt.Printf("  页面:  http://localhost%s/\n", addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Printf("HTTP 服务退出: %v", err)
		os.Exit(1)
	}
}

// exampleFile 是 example/*.json 的文件结构。
type exampleFile struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Params      json.RawMessage `json:"params"`
}

// loadExampleParams 从算例文件解析出 phys.Params。
func loadExampleParams(path string) (phys.Params, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return phys.Params{}, fmt.Errorf("读取算例失败: %w", err)
	}
	var ex exampleFile
	if err := json.Unmarshal(data, &ex); err != nil {
		return phys.Params{}, fmt.Errorf("算例 JSON 解析失败: %w", err)
	}
	var p phys.Params
	if err := json.Unmarshal(ex.Params, &p); err != nil {
		return phys.Params{}, fmt.Errorf("算例 params 解析失败: %w", err)
	}
	p.SetDefaults()
	if err := p.Validate(); err != nil {
		return phys.Params{}, err
	}
	return p, nil
}

// runV 对算例执行一次单间距核算并打印三项势能。
func runV(path, hStr string) {
	p, err := loadExampleParams(path)
	if err != nil {
		fail("%v", err)
	}
	var hNm float64
	if _, err := fmt.Sscanf(hStr, "%g", &hNm); err != nil {
		fail("间距参数 %q 不是数值", hStr)
	}
	it, err := phys.TotalAtNm(hNm, p)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("== 单间距核算：%s ==\n", p.Describe())
	fmt.Printf("h        = %.6g nm\n", it.HNm)
	fmt.Printf("Debye 长度 = %.6g nm\n", it.DebyeNm)
	fmt.Printf("V_el     = %.6g J\n", it.VelJ)
	fmt.Printf("V_vdW    = %.6g J\n", it.VvdWJ)
	fmt.Printf("V        = %.6g J (%.6g kT)\n", it.VJ, it.VKT)
}

// curveOptions 是 curve 子命令的选项。
type curveOptions struct {
	points int
	log    bool
}

// parseCurveOptions 解析 curve 子命令的 --points 与 --log。
func parseCurveOptions(args []string) (string, curveOptions, error) {
	opt := curveOptions{points: 300}
	path := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--points":
			if i+1 >= len(args) {
				return "", opt, fmt.Errorf("--points 缺少取值")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n <= 0 {
				return "", opt, fmt.Errorf("--points 需要正整数，实际 %q", args[i])
			}
			opt.points = n
		case "--log":
			opt.log = true
		default:
			if path != "" {
				return "", opt, fmt.Errorf("多余参数 %q", args[i])
			}
			path = args[i]
		}
	}
	if path == "" {
		return "", opt, fmt.Errorf("缺少算例文件参数")
	}
	return path, opt, nil
}

// runCurve 核算一条曲线并打印逐点 V(h) 与势垒结论。
func runCurve(args []string) {
	path, opt, err := parseCurveOptions(args)
	if err != nil {
		fail("%v", err)
	}
	p, err := loadExampleParams(path)
	if err != nil {
		fail("%v", err)
	}
	hMin, hMax, err := phys.HGridBounds(p)
	if err != nil {
		fail("%v", err)
	}
	var g barrier.Grid
	if opt.log {
		g, err = barrier.NewLogGrid(hMin, hMax, opt.points)
	} else {
		g, err = barrier.NewGrid(hMin, hMax, opt.points)
	}
	if err != nil {
		fail("%v", err)
	}
	res, err := barrier.Build(p, g)
	if err != nil {
		fail("%v", err)
	}
	fmt.Println(res.Summary())
	fmt.Println()
	fmt.Printf("h_nm\tV_el_J\tV_vdW_J\tV_J\n")
	for _, pt := range res.Points {
		fmt.Printf("%.6g\t%.6g\t%.6g\t%.6g\n", pt.HNm, pt.VelJ, pt.VvdWJ, pt.VJ)
	}
}

// runCheck 对算例执行交叉规则自查。
func runCheck(path string) {
	p, err := loadExampleParams(path)
	if err != nil {
		fail("%v", err)
	}
	hMin, hMax, err := phys.HGridBounds(p)
	if err != nil {
		fail("%v", err)
	}
	g, err := barrier.NewGrid(hMin, hMax, 300)
	if err != nil {
		fail("%v", err)
	}
	rep := cross.RunAll(p, g)
	fmt.Printf("== 交叉规则自查：%s ==\n", p.Describe())
	fmt.Print(rep.Format())
	if rep.AllPass() {
		fmt.Println("结果: 全部 PASS")
	} else {
		fmt.Println("结果: 存在 FAIL")
		os.Exit(1)
	}
}

// fail 把错误写入 stderr 并以退出码 1 结束。
func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "dlvo-pot: "+format+"\n", a...)
	os.Exit(1)
}
