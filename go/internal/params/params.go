// Package params 定义 VTS tracking 参数表与安全限幅元数据。
//
// 移植自 main.py 的 PARAM_ORDER / PARAM_RANGES / PARAM_INFO。
package params

// Order 是注入顺序：VTS 只接受这些内置 tracking 参数（本机实测）。
var Order = []string{
	"FaceAngleX", "FaceAngleY", "FaceAngleZ",
	"FacePositionX", "FacePositionY", "FacePositionZ",
	"BodyAngleX", "BodyAngleY", "BodyAngleZ",
	"EyeOpenLeft", "EyeOpenRight",
	"MouthOpen", "MouthSmile", "MouthX",
	"BrowLeftY", "BrowRightY",
	"CheekPuff", "TongueOut",
}

// HeadAxes 是头部仲裁涉及的三个轴。
var HeadAxes = []string{"FaceAngleX", "FaceAngleY", "FaceAngleZ"}

// Range 是一个参数的合法注入区间。
type Range struct{ Lo, Hi float64 }

// Ranges 对应 main.py 的 PARAM_RANGES。
var Ranges = map[string]Range{
	"FaceAngleX": {-30, 30}, "FaceAngleY": {-30, 30}, "FaceAngleZ": {-90, 90},
	"FacePositionX": {-15, 15}, "FacePositionY": {-15, 15}, "FacePositionZ": {-10, 10},
	"BodyAngleX": {-50, 50}, "BodyAngleY": {-50, 50}, "BodyAngleZ": {-50, 50},
	"EyeOpenLeft": {0, 1}, "EyeOpenRight": {0, 1},
	"MouthOpen": {0, 1}, "MouthSmile": {0, 1}, "MouthX": {-1, 1},
	"BrowLeftY": {0, 1}, "BrowRightY": {0, 1},
	"CheekPuff": {0, 1}, "TongueOut": {0, 1},
}

// Info 是界面「参数表」页展示用的一行说明。
type Info struct {
	Name  string `json:"name"`
	Use   string `json:"use"`
	Range string `json:"range"`
}

// InfoRows 对应 main.py 的 PARAM_INFO。
var InfoRows = []Info{
	{"FaceAngleX", "头部左右 ParamAngleX", "-30 ~ 30 度"},
	{"FaceAngleY", "头部上下 ParamAngleY", "-30 ~ 30 度"},
	{"FaceAngleZ", "歪头 ParamAngleZ", "-90 ~ 90 度"},
	{"FacePositionX/Y/Z", "面部位置偏移", "±15 / ±15 / ±10"},
	{"BodyAngleX/Y/Z", "身体摆动 ParamBodyAngle*", "-50 ~ 50"},
	{"EyeOpenLeft/Right", "眨眼 ParamEyeLOpen/ROpen", "0 ~ 1（0.52 ≈ 睁开）"},
	{"MouthOpen", "张嘴 ParamMouthOpenY", "0 ~ 1"},
	{"MouthSmile / MouthX", "嘴角 ParamMouthForm", "0~1 / -1~1"},
	{"BrowLeftY / BrowRightY", "眉毛 ParamBrow*Y", "0 ~ 1"},
	{"CheekPuff / TongueOut", "鼓腮 / 吐舌", "0 ~ 1"},
}

// NewPose 返回一个所有参数字段为 0 的姿态表。
func NewPose() map[string]float64 {
	p := make(map[string]float64, len(Order))
	for _, k := range Order {
		p[k] = 0
	}
	return p
}
