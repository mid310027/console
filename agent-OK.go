package main

import (
    "encoding/json"
    "log"
    "net/http"
    "os/exec"
    "os"
    "time"
    "bytes"
    "path/filepath"
)

type RestartResult struct {
    Killed   bool   `json:"killed"`
    NotFound bool   `json:"notFound"`
    Started  bool   `json:"started"`
    Error    string `json:"error,omitempty"`
}

func startHeartbeat(serverURL, hostname, ip string) {
    go func() {
        for {
            body := []byte(`{"hostname":"` + hostname + `","ip":"` + ip + `"}`)
            http.Post(serverURL+"/heartbeat", "application/json", bytes.NewBuffer(body))
            time.Sleep(10 * time.Second)
        }
    }()
}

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
    log.Println("收到 /restart 請求")
    app := r.URL.Query().Get("app")
    if app == "" {
        http.Error(w, "missing app param", http.StatusBadRequest)
        log.Println("/restart 結束：缺少 app 參數")
        return
    }
    exeName := filepath.Base(app)
    result := RestartResult{}

    // 關閉程式
    cmd := exec.Command("taskkill", "/IM", exeName, "/F")
    err := cmd.Run()
    if err != nil {
        if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 128 {
            result.NotFound = true
            // 不 return，繼續往下執行啟動程式
        } else {
            result.Error = "taskkill failed"
            writeJSON(w, result)
            log.Println("/restart 結束：taskkill failed")
            return
        }
    } else {
        result.Killed = true
    }

    // 啟動程式
    err = exec.Command("cmd", "/C", "start", "", app).Start()
    if err != nil {
        result.Started = false
        result.Error = "start failed"
    } else {
        result.Started = true
    }

    writeJSON(w, result)
    log.Println("/restart 結束：已回傳 JSON")
}

func writeJSON(w http.ResponseWriter, v interface{}) {
    log.Printf("writeJSON: %+v", v)
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    json.NewEncoder(w).Encode(v)
}

func main() {
    hostname, _ := os.Hostname()
    ip := "192.168.170.69" // TODO: 可自動偵測本機 IP
    startHeartbeat("http://console.88gt.net:3000", hostname, ip)
    http.HandleFunc("/restart", corsHandler)
    log.Println("Agent running on :8888")
    log.Fatal(http.ListenAndServe(":8888", nil))
} 