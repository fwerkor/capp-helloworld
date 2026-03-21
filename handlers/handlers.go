package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

type PageData struct {
	Title         string
	Message       string
	Time          string
	VisitorIP     string
	Background    template.CSS
	AppName       string
	Version       string
	BuildTime     string
	HostExecReady bool
}

type hostexecResponse struct {
	OK       bool   `json:"ok"`
	ExitCode int    `json:"exit_code"`
	Success  bool   `json:"success"`
	Output   string `json:"output"`
}

var buildMeta = struct {
	AppName   string
	Version   string
	BuildTime string
}{
	AppName:   "helloworld",
	Version:   "dev",
	BuildTime: "unknown",
}

func SetupRoutes(appName, version, buildTime string) *mux.Router {
	buildMeta.AppName = appName
	buildMeta.Version = version
	buildMeta.BuildTime = buildTime

	router := mux.NewRouter()
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	router.HandleFunc("/", homeHandler).Methods(http.MethodGet)
	router.HandleFunc("/healthz", healthHandler).Methods(http.MethodGet)
	router.HandleFunc("/api/hello", apiHandler).Methods(http.MethodGet)
	router.HandleFunc("/api/host-time", hostTimeHandler).Methods(http.MethodGet)
	return router
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	ip := r.RemoteAddr
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		ip = forwarded
	}

	data := PageData{
		Title:         "CAPP Hello World",
		Message:       "欢迎来到 CapOS 的美丽世界！",
		Time:          time.Now().Format("2006-01-02 15:04:05"),
		VisitorIP:     ip,
		Background:    template.CSS(getRandomBackground()),
		AppName:       buildMeta.AppName,
		Version:       buildMeta.Version,
		BuildTime:     buildMeta.BuildTime,
		HostExecReady: hostexecReady(),
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "模板解析错误: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "模板渲染错误: "+err.Error(), http.StatusInternalServerError)
	}
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func apiHandler(w http.ResponseWriter, _ *http.Request) {
	sendJSON(w, http.StatusOK, map[string]any{
		"message":        "Hello from Go API!",
		"status":         "success",
		"timestamp":      time.Now().Format(time.RFC3339),
		"version":        buildMeta.Version,
		"hostexec_ready": hostexecReady(),
	})
}

func hostTimeHandler(w http.ResponseWriter, _ *http.Request) {
	if !hostexecReady() {
		sendJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":    false,
			"error": "hostexec bridge is not available in this container",
		})
		return
	}

	candidates := [][]string{
		{"/bin/date", "+%Y-%m-%d %H:%M:%S %Z"},
		{"/usr/bin/date", "+%Y-%m-%d %H:%M:%S %Z"},
	}

	var lastErr error
	for _, candidate := range candidates {
		response, err := invokeHostexec(candidate[0], candidate[1:]...)
		if err == nil && response.Success {
			sendJSON(w, http.StatusOK, map[string]any{
				"ok":        true,
				"message":   "host time loaded",
				"time":      strings.TrimSpace(response.Output),
				"exit_code": response.ExitCode,
			})
			return
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = fmt.Errorf("hostexec exited with code %d: %s", response.ExitCode, strings.TrimSpace(response.Output))
		}
	}

	sendJSON(w, http.StatusBadGateway, map[string]any{
		"ok":    false,
		"error": lastErr.Error(),
	})
}

func hostexecReady() bool {
	return strings.TrimSpace(os.Getenv("CAPOS_HOSTEXEC_URL")) != "" &&
		strings.TrimSpace(os.Getenv("CAPOS_HOSTEXEC_TOKEN_FILE")) != "" &&
		strings.TrimSpace(os.Getenv("CAPOS_HOSTEXEC_APP")) != "" &&
		strings.TrimSpace(os.Getenv("CAPOS_HOSTEXEC_USER")) != ""
}

func invokeHostexec(command string, args ...string) (hostexecResponse, error) {
	endpoint := strings.TrimSpace(os.Getenv("CAPOS_HOSTEXEC_URL"))
	tokenPath := strings.TrimSpace(os.Getenv("CAPOS_HOSTEXEC_TOKEN_FILE"))
	app := strings.TrimSpace(os.Getenv("CAPOS_HOSTEXEC_APP"))
	user := strings.TrimSpace(os.Getenv("CAPOS_HOSTEXEC_USER"))
	if endpoint == "" || tokenPath == "" || app == "" || user == "" {
		return hostexecResponse{}, fmt.Errorf("hostexec environment is incomplete")
	}

	tokenBytes, err := os.ReadFile(tokenPath)
	if err != nil {
		return hostexecResponse{}, fmt.Errorf("failed to read hostexec token: %w", err)
	}
	body := strings.Join(append([]string{command}, args...), "\n")

	req, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(body))
	if err != nil {
		return hostexecResponse{}, fmt.Errorf("failed to build hostexec request: %w", err)
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	req.Header.Set("X-CapOS-App", app)
	req.Header.Set("X-CapOS-User", user)
	req.Header.Set("X-CapOS-Token", strings.TrimSpace(string(tokenBytes)))

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return hostexecResponse{}, fmt.Errorf("hostexec request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return hostexecResponse{}, fmt.Errorf("hostexec gateway returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}

	var payload hostexecResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return hostexecResponse{}, fmt.Errorf("failed to decode hostexec response: %w", err)
	}
	return payload, nil
}

func sendJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func getRandomBackground() string {
	colors := []string{
		"linear-gradient(135deg, #667eea 0%, #764ba2 100%)",
		"linear-gradient(135deg, #f093fb 0%, #f5576c 100%)",
		"linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)",
		"linear-gradient(135deg, #43e97b 0%, #38f9d7 100%)",
		"linear-gradient(135deg, #fa709a 0%, #fee140 100%)",
	}
	return colors[time.Now().Minute()%len(colors)]
}
