// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"encoding/json"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/Yescrypt/ToolBook/schema"
)

const (
	toolSchemaURL     = "https://github.com/Yescrypt/ToolBook/schema/tool.v1.json"
	workflowSchemaURL = "https://github.com/Yescrypt/ToolBook/schema/workflow.v1.json"
)

var toolSchema, workflowSchema *jsonschema.Schema

func init() {
	c := jsonschema.NewCompiler()
	for _, name := range []string{"tool.v1.json", "workflow.v1.json"} {
		b, err := schema.FS.ReadFile(name)
		if err != nil {
			panic("validate: missing embedded schema " + name + ": " + err.Error())
		}
		var doc any
		if err := json.Unmarshal(b, &doc); err != nil {
			panic("validate: parse embedded schema " + name + ": " + err.Error())
		}
		url := toolSchemaURL
		if name == "workflow.v1.json" {
			url = workflowSchemaURL
		}
		if err := c.AddResource(url, doc); err != nil {
			panic("validate: add schema resource " + name + ": " + err.Error())
		}
	}
	var err error
	toolSchema, err = c.Compile(toolSchemaURL)
	if err != nil {
		panic("validate: compile tool schema: " + err.Error())
	}
	workflowSchema, err = c.Compile(workflowSchemaURL)
	if err != nil {
		panic("validate: compile workflow schema: " + err.Error())
	}
}

// validateSchema runs raw (already json.Unmarshal'd into `any`) document
// data against the tool or workflow JSON Schema and reports every
// violation as an E_SCHEMA finding.
func validateSchema(sch *jsonschema.Schema, data any, file string) []Finding {
	err := sch.Validate(data)
	if err == nil {
		return nil
	}
	ve, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return []Finding{newFinding(file, "", ESchema, "%s", err.Error())}
	}
	var findings []Finding
	for _, leaf := range ve.BasicOutput().Errors {
		if leaf.Error == nil {
			continue
		}
		pointer := leaf.InstanceLocation
		if pointer == "" {
			pointer = "/"
		}
		findings = append(findings, newFinding(file, pointer, ESchema, "%s", leaf.Error))
	}
	if len(findings) == 0 {
		findings = append(findings, newFinding(file, "/", ESchema, "%s", err.Error()))
	}
	return findings
}
