// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api_test

import (
	"net/http"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/catalogue"
)

func TestToolboxPreferencesAndScan(t *testing.T) {
	e := newEnv(t)
	const route = "/api/v1/toolbox/preferences"
	type state struct {
		Revision string                `json:"revision"`
		Data     catalogue.Preferences `json:"data"`
	}
	var initial, saved, read state
	if code, _ := e.do("GET", route, nil, &initial); code != http.StatusOK {
		t.Fatalf("initial GET: %d", code)
	}
	var previous *catalogue.Inventory
	if code, _ := e.do("GET", "/api/v1/toolbox/scan", nil, &previous); code != http.StatusOK || previous != nil {
		t.Fatalf("empty scan cache: %d, %+v", code, previous)
	}
	var inventory catalogue.Inventory
	if code, _ := e.do("POST", "/api/v1/toolbox/scan", nil, &inventory); code != http.StatusOK || len(inventory.Tools) != 2 {
		t.Fatalf("scan: %d, %+v", code, inventory.Tools)
	}
	if code, _ := e.do("GET", "/api/v1/toolbox/scan", nil, &previous); code != http.StatusOK ||
		previous == nil || !previous.ScannedAt.Equal(inventory.ScannedAt) || len(previous.Tools) != 2 {
		t.Fatalf("persisted scan: %d, %+v", code, previous)
	}
	initial.Data.Devices = []catalogue.Device{{ID: "device-1", Name: "Local machine", Inventory: inventory}}
	initial.Data.Collections = []catalogue.Collection{{ID: "local-files", Name: "Local files", Slugs: []string{"curl"}}}
	if code, _ := e.do("PUT", route, initial, &saved); code != http.StatusOK || saved.Revision == initial.Revision {
		t.Fatalf("save: %d, %+v", code, saved)
	}
	if code, _ := e.do("PUT", route, initial, nil); code != http.StatusConflict {
		t.Fatalf("stale revision: %d", code)
	}
	if code, _ := e.do("GET", route, nil, &read); code != http.StatusOK || read.Revision != saved.Revision ||
		len(read.Data.Devices) != 1 || len(read.Data.Collections) != 1 {
		t.Fatalf("reload: %d, %+v", code, read)
	}
	read.Data.Devices[0].Inventory.Tools["curl"] = catalogue.Detection{Status: "found", Binary: "/tmp/curl"}
	if code, _ := e.do("PUT", route, read, nil); code != http.StatusBadRequest {
		t.Fatalf("invalid snapshot: %d", code)
	}
}

func TestToolboxPreviewLeavesNotesInTheirOwnFlow(t *testing.T) {
	e := newEnv(t)
	if code, _ := e.do("POST", "/api/v1/notes", map[string]string{
		"title": "Private checklist",
		"body":  "Keep this text local.",
	}, nil); code != http.StatusCreated {
		t.Fatalf("create note: %d", code)
	}
	if code, _ := e.do("PATCH", "/api/v1/tools/curl", map[string]string{"name": "cURL"}, nil); code != http.StatusOK {
		t.Fatalf("edit tool: %d", code)
	}
	var preview struct {
		Files []string `json:"files"`
	}
	if code, _ := e.do("GET", "/api/v1/toolbox/changes", nil, &preview); code != http.StatusOK ||
		len(preview.Files) != 1 || preview.Files[0] != "data/tools/curl.json" {
		t.Fatalf("preview: %d, %+v", code, preview)
	}
}

func TestASVSCsvPreview(t *testing.T) {
	e := newEnv(t)
	route := "/api/v1/toolbox/asvs/preview"
	header := "chapter_id,chapter_name,section_id,section_name,req_id,req_description,L\n"
	row := "V14,Data Protection,V14.2,General,V14.2.1,\"Keep private data out of URLs, including API keys.\",1\n"
	var items []catalogue.Requirement
	if code, _ := e.do("POST", route, map[string]string{"csv": header + row}, &items); code != 200 ||
		len(items) != 1 || items[0].ID != "V14.2.1" || items[0].Status != "pending" {
		t.Fatalf("ASVS preview: %d, %+v", code, items)
	}
	if code, _ := e.do("POST", route, map[string]string{"csv": header + row + row}, nil); code != 400 {
		t.Fatalf("duplicate requirement status: %d", code)
	}
}
