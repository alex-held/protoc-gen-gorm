package main

import (
	"github.com/alex-held/protoc-gen-gorm/plugin"

	"github.com/bufbuild/protoplugin"
)

func main() {
	p := plugin.New()
	protoplugin.Main(p, protoplugin.WithVersion(p.Version))
}
