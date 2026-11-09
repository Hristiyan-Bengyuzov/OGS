package main

import (
	"log"
	"os"

	"github.com/swaggo/swag"
	"github.com/swaggo/swag/gen"
)

func main() {
	err := gen.New().Build(&gen.Config{
		SearchDir:          ".",
		MainAPIFile:        "cmd/api/main.go",
		OutputDir:          "docs/swagger",
		OutputTypes:        []string{"go", "json", "yaml"},
		PropNamingStrategy: swag.CamelCase,
		ParseDepth:         100,
		ParseGoList:        true,
		OverridesFile:      gen.DefaultOverridesFile,
		CollectionFormat:   "csv",
		LeftTemplateDelim:  "{{",
		RightTemplateDelim: "}}",
		Debugger:           log.New(os.Stdout, "", log.LstdFlags),
	})
	if err != nil {
		log.Fatalf("generate swagger docs (run this from the backend folder): %v", err)
	}
}
