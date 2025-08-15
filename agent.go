package main

import (
    "fmt"
    "log"
    "net/http"
    "os/exec"
    "path/filepath"
    "strings"
)

func corsHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
    if r.Method == "OPTIONS" {
        return
    }
    restartHandler(w, r)
}

func restartHandler(w http.ResponseWriter, r *http.Request) {
    app := r.URL.Query().Get("app")
    if app == "" {
        http.Error(w, "missing app param", http.StatusBadRequest)
        return
    }
    exeName := filepath.Base(app)
    // 執行 taskkill
    out, err := exec.Command("taskkill", "/IM", exeName, "/F").CombinedOutput()
    if err != nil {
        // 檢查是否為「找不到進程」的錯誤
        if strings.Contains(string(out), "not found") || strings.Contains(string(out), "找不到") {
            w.WriteHeader(http.StatusOK)
            fmt.Fprintf(w, "no such process, continue to restart\n")
        } else {
            http.Error(w, "taskkill failed: "+string(out), http.StatusInternalServerError)
            return
        }
    }
    // 啟動程式
    err = exec.Command("cmd", "/C", "start", "", app).Start()
    if err != nil {
        http.Error(w, "failed to start: "+err.Error(), http.StatusInternalServerError)
        return
    }
    fmt.Fprintf(w, "restarted %s", app)
}

func main() {
    http.HandleFunc("/restart", corsHandler)
    log.Println("Agent running on :8888")
    log.Fatal(http.ListenAndServe(":8888", nil))
} 