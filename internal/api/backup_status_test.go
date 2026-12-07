// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
)

func TestBackupStatusRemindsOnlyWhenUserHasDataAndNoRecentExport(t *testing.T) {
	e := newEnv(t)
	var got struct {
		UserCommands int  `json:"user_commands"`
		Remind       bool `json:"remind"`
	}
	if code, _ := e.do(http.MethodGet, "/api/v1/backup/status", nil, &got); code != 200 || got.Remind {
		t.Fatalf("no user data must not nag: %d %+v", code, got)
	}
	if _, err := e.st.ImportBatch(context.Background(), store.ImportBatch{ToolSlug: "nmap", Add: []model.Command{{
		Category: "scan", Title: model.LangText{EN: "mine"}, Command: "nmap -sn {{CIDR}}",
		Explanation: model.Explanation{EN: &model.ExplanationBody{Summary: "m"}}, Risk: model.RiskPassive,
	}}}); err != nil {
		t.Fatal(err)
	}
	if e.do(http.MethodGet, "/api/v1/backup/status", nil, &got); !got.Remind || got.UserCommands != 1 {
		t.Fatalf("user data without a backup must nag: %+v", got)
	}
	if code, _ := e.do(http.MethodGet, "/api/v1/export/backup", nil, nil); code != 200 {
		t.Fatalf("export: %d", code)
	}
	if e.do(http.MethodGet, "/api/v1/backup/status", nil, &got); got.Remind {
		t.Fatalf("a fresh export must silence the reminder: %+v", got)
	}
}
