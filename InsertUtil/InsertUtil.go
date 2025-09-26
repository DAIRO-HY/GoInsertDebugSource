package InsertUtil

import (
	"GoInsertDebugSource/Application"
	"GoInsertDebugSource/FileUtil"
	"GoInsertDebugSource/Global"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// 记录插入代码行数
var count int

func Start() {
	for _, it := range Global.GoFileList {
		insert(it)
	}
	makeDebugTimerGoFile()
}

func insert(path string) {

	//if strings.HasSuffix(path, "/main.go") {
	//	return
	//}

	goCode := FileUtil.ReadText(path) //先统一换行符
	goCode = strings.ReplaceAll(goCode, "\r\n", "\n")
	goCode = strings.ReplaceAll(goCode, "\r", "\n")

	lines := strings.Split(goCode, "\n")
	newLines := make([]string, 0)

	//标记是否有插入代码
	hasInsert := false

	startFindFlag := false
	for _, line := range lines {
		newLines = append(newLines, line)
		//if strings.HasPrefix(line, "var ") {
		//	continue
		//}
		temp := strings.TrimSpace(line)
		if strings.HasPrefix(temp, "package") {
			newLines = append(newLines, `
				import (
					"DairoNPS/DebugTimer"
				)`)
			if strings.HasSuffix(path, "main.go") {
				newLines = append(newLines, `
				import (
					_ "DairoNPS/DebugTimer"
				)`)
			}
			continue
		}
		//
		//if len(temp) == 0 {
		//	continue
		//}
		//if temp == "}" {
		//	continue
		//}
		//if temp == ")" {
		//	continue
		//}
		//if strings.HasPrefix(temp, "\"") {
		//	continue
		//}
		//if strings.HasPrefix(temp, "package") {
		//	newLines = append(newLines, `
		//		import (
		//			"DairoNPS/DebugTimer"
		//		)`)
		//	continue
		//}
		//if strings.HasPrefix(temp, "//") {
		//	continue
		//}
		//if strings.HasPrefix(temp, "/*") {
		//	continue
		//}
		//if strings.HasPrefix(temp, "_ ") {
		//	continue
		//}
		//if strings.HasPrefix(temp, "const ") {
		//	continue
		//}
		//if strings.HasPrefix(temp, "*") {
		//	continue
		//}
		//if strings.HasPrefix(temp, "import") {
		//	continue
		//}
		//if strings.HasPrefix(temp, "switch ") {
		//	continue
		//}
		//if strings.HasPrefix(temp, "case ") {
		//	continue
		//}
		//if strings.HasPrefix(temp, "panic(") {
		//	continue
		//}
		//if strings.HasPrefix(temp, "return") {
		//	continue
		//}
		//if strings.HasSuffix(temp, ":=") { //这不是一行完整的代码
		//	continue
		//}
		//if strings.HasSuffix(temp, ",") {
		//	continue
		//}
		//if strings.HasSuffix(temp, "(") {
		//	continue
		//}
		//if strings.HasSuffix(temp, "+") {
		//	continue
		//}
		//if strings.HasSuffix(temp, "\"") {
		//	continue
		//}
		//if strings.HasSuffix(temp, " struct {") { //这不是一行完整的代码
		//	continue
		//}
		//
		//if strings.HasSuffix(temp, " int") ||
		//	strings.HasSuffix(temp, " int64") ||
		//	strings.HasSuffix(temp, " int32") ||
		//	strings.HasSuffix(temp, " int16") ||
		//	strings.HasSuffix(temp, " int6") ||
		//	strings.HasSuffix(temp, " float32") ||
		//	strings.HasSuffix(temp, " float64") ||
		//	strings.HasSuffix(temp, " bool") ||
		//	strings.HasSuffix(temp, " string") { //这仅仅是定义变量
		//	continue
		//}

		if !startFindFlag {
			if strings.HasPrefix(temp, "func ") || strings.HasPrefix(temp, "for ") || strings.HasPrefix(temp, "if ") {
				startFindFlag = true
			}
		}
		if startFindFlag {
			if strings.Contains(temp, "{") {
				count++
				newLines = append(newLines, "DebugTimer.Add"+strconv.Itoa(count)+"()")
				hasInsert = true
				startFindFlag = false
			}
		}
	}
	if !hasInsert {
		return
	}

	newSrc := strings.Join(newLines, "\n")
	savePath := Application.Args.TargetDir + strings.ReplaceAll(path, Application.Args.SourceDir, "")
	FileUtil.WriteText(savePath, newSrc)
}

func makeDebugTimerGoFile() {
	var srcAddSb strings.Builder
	var srcGetSb strings.Builder
	srcAddSb.WriteString(`
		package DebugTimer
		
		import ("math"
			"net/http"
			"strconv"
)
func init() {
	http.HandleFunc("/debugger_info", func(writer http.ResponseWriter, request *http.Request) {

		// 设置 Content-Type 头部信息
		writer.Header().Set("Content-Type", "text/plain;charset=UTF-8")
		writer.WriteHeader(http.StatusOK) // 设置状态码
		writer.Write([]uint8(getDebugInfo()))
	})
}
		`)
	for i := 1; i <= count; i++ {
		addMethodSource := `
			var T{index} = math.MinInt
			func Add{index}() {
				if T{index} == math.MaxInt {
					T{index} = math.MinInt
				} else {
					T{index}++
				}
			}`
		addMethodSource = strings.ReplaceAll(addMethodSource, "{index}", strconv.Itoa(i))
		srcAddSb.WriteString(addMethodSource)

		getMethodSource := `"T{index} = " + strconv.Itoa(T{index}) + "\n" +` + "\n"
		getMethodSource = strings.ReplaceAll(getMethodSource, "{index}", strconv.Itoa(i))
		srcGetSb.WriteString(getMethodSource)
	}
	savePath := Application.Args.TargetDir + "/DebugTimer/DebugTimer.go"

	srcGetSb.WriteString("\"\"")
	code := srcAddSb.String() + "\n func getDebugInfo() string{\n return " + srcGetSb.String() + "\n}"

	//创建文件夹先
	os.Mkdir(filepath.Dir(savePath), os.ModePerm)
	FileUtil.WriteText(savePath, code)
}
