package main

import (
	"bufio"
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"vtsmc/internal/config"
	"vtsmc/internal/params"
	"vtsmc/internal/state"
	"vtsmc/internal/vts"
)

// calibAxis 是一条标定轴（对应 main.py 的 CALIB_AXES）。
type calibAxis struct {
	Key   string // config.safe 里的字段名
	Param string // VTS 参数名
	Title string
	Note  string
}

var calibAxes = []calibAxis{
	{"face_angle_y", "FaceAngleY", "头部上下（Y）", "本机实测 FaceAngleY 会被 ×1.5 映射到 ParamAngleY(±30)"},
	{"face_angle_z", "FaceAngleZ", "歪头（Z）", "本机实测 FaceAngleZ 会被 ×1.2 映射到 ParamAngleZ(±30)"},
	{"body_angle", "BodyAngleX", "身体摆动", "ParamBodyAngle* 设计范围 ±10"},
	{"face_position_y", "FacePositionY", "面部位置上下", "超过 10 会联动 ParamMouthOpenY（莫名张嘴）"},
}

func safeValue(c *config.Config, key string) float64 {
	switch key {
	case "face_angle_y":
		return c.Safe.FaceAngleY
	case "face_angle_z":
		return c.Safe.FaceAngleZ
	case "body_angle":
		return c.Safe.BodyAngle
	case "face_position_y":
		return c.Safe.FacePositionY
	}
	return 10
}

func setSafeValue(c *config.Config, key string, v float64) {
	switch key {
	case "face_angle_y":
		c.Safe.FaceAngleY = v
	case "face_angle_z":
		c.Safe.FaceAngleZ = v
	case "body_angle":
		c.Safe.BodyAngle = v
	case "face_position_y":
		c.Safe.FacePositionY = v
	}
}

// runCalibrate 是安全限幅标定向导（对应 main.py 的 calibrate）。
//
// 按轴推正弦让用户看模型反应，把确认的阈值写回 safe.*。
// 写回前先备份配置文件 —— 这是唯一会改动用户 safe 段的入口。
func runCalibrate(st *state.State) {
	cfg := st.Snapshot()
	client := vts.NewClient(cfg, st.Paths().TokenPath, st.Log)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	if err := client.Connect(ctx); err != nil {
		fmt.Println("连接失败：请先启动 VTube Studio 并加载模型。")
		fmt.Println("原因：", err)
		return
	}
	defer client.Close()

	fmt.Println(strings.Repeat("=", 62))
	fmt.Println(" 安全限幅标定：每个轴会缓慢推到「当前阈值」，注意看模型有没有")
	fmt.Println(" 拉伸 / 破面 / 莫名张嘴。回车 = 保留当前值，输入数字 = 改成新值。")
	fmt.Println(strings.Repeat("=", 62))

	in := bufio.NewScanner(os.Stdin)
	answers := map[string]float64{}
	for _, ax := range calibAxes {
		limit := safeValue(&cfg, ax.Key)
		fmt.Printf("\n【%s】当前阈值 %.1f（%s）\n", ax.Title, limit, ax.Note)
		fmt.Printf("  推到 +%.1f 度……\n", limit)

		start := time.Now()
		for time.Since(start) < 2400*time.Millisecond {
			e := float64(time.Since(start)) / float64(2400*time.Millisecond)
			v := limit * math.Sin(e*math.Pi) // 0 → +limit → 0
			pose := params.NewPose()
			pose["EyeOpenLeft"] = cfg.Motion.EyeOpenNeutral
			pose["EyeOpenRight"] = cfg.Motion.EyeOpenNeutral
			pose[ax.Param] = v
			if ax.Param != "FaceAngleZ" {
				pose["BodyAngleX"] = 0
			}
			values := make([]float64, len(params.Order))
			for i, k := range params.Order {
				values[i] = pose[k]
			}
			if err := client.InjectParams(params.Order, values); err != nil {
				fmt.Println("  注入失败：", err)
				break
			}
			time.Sleep(16 * time.Millisecond)
		}

		fmt.Printf("  新阈值（回车保持 %.1f）：", limit)
		raw := ""
		if in.Scan() {
			raw = strings.TrimSpace(in.Text())
		}
		if raw != "" {
			v, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				fmt.Println("  非数字，保持原值。")
				continue
			}
			answers[ax.Key] = math.Max(1.0, math.Min(90.0, v))
		}
	}

	if len(answers) == 0 {
		fmt.Println("\n没有改动，未写入配置。")
		return
	}

	// 写回前备份
	paths := st.Paths()
	stamp := time.Now().Format("20060102-150405")
	backup := filepath.Join(paths.DataDir, "vts_config.backup-"+stamp+".json")
	data, err := os.ReadFile(paths.ConfigPath)
	if err != nil {
		fmt.Println("\n备份失败，取消写入：" + err.Error())
		return
	}
	if err := os.WriteFile(backup, data, 0o644); err != nil {
		fmt.Println("\n备份失败，取消写入：" + err.Error())
		return
	}
	fmt.Println("\n已备份配置：" + backup)

	newCfg := st.Snapshot()
	for k, v := range answers {
		setSafeValue(&newCfg, k, v)
	}
	st.Replace(newCfg)
	parts := make([]string, 0, len(answers))
	for k, v := range answers {
		parts = append(parts, fmt.Sprintf("%s=%.1f", k, v))
	}
	fmt.Println("已写入 safe：" + strings.Join(parts, ", "))
	fmt.Println("可以用 vtsmc --diag 复现检查。")
}
