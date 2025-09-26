package main

import (
	"GoInsertDebugSource/Application"
	"GoInsertDebugSource/Global"
	"GoInsertDebugSource/InsertUtil"
)

func main() {
	Application.Init()
	Global.Init()
	InsertUtil.Start()
}
