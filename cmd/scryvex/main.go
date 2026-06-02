package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/chrisalvir/scryvex/internal/database"
	"github.com/chrisalvir/scryvex/internal/vicohome"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"
)

const version = "2.1.0-ha"

type cameraInput struct {
	Name     string          `json:"name"`
	URL      string          `json:"url"`
	Type     string          `json:"type"`
	Enabled  *bool           `json:"enabled"`
	AIStatus *bool           `json:"ai_status"`
	HasAuth  bool            `json:"has_auth"`
	AuthData json.RawMessage `json:"auth_data"`
}

type omniImportInput struct {
	DBPath string `json:"db_path"`
}

type omniCameraRow struct {
	Name     string
	URL      string
	Type     string
	HasAuth  bool
	Enabled  bool
	AIStatus bool
	AuthData string
}

type cameraResponse struct {
	ID             uint       `json:"id"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
	Name           string     `json:"name"`
	URL            string     `json:"url"`
	Type           string     `json:"type"`
	Enabled        bool       `json:"enabled"`
	AIStatus       bool       `json:"ai_status"`
	HasAuth        bool       `json:"has_auth"`
	MotionDetected bool       `json:"motion_detected"`
	MotionAt       *time.Time `json:"motion_at,omitempty"`
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func go2rtcAPI() string {
	return strings.TrimRight(env("GO2RTC_API", "http://localhost:1984/api/streams"), "/")
}

func unwrapRingToken(token string) string {
	current := strings.TrimSpace(token)
	for i := 0; i < 3; i++ {
		padded := current + strings.Repeat("=", (4-len(current)%4)%4)
		raw, err := base64.StdEncoding.DecodeString(padded)
		if err != nil {
			return current
		}
		var payload map[string]any
		if err := json.Unmarshal(raw, &payload); err != nil {
			return current
		}
		next, ok := payload["rt"].(string)
		if !ok || next == "" {
			return current
		}
		current = next
	}
	return current
}

func cameraAuth(cam database.Camera) map[string]any {
	if strings.TrimSpace(cam.AuthData) == "" {
		return map[string]any{}
	}
	var auth map[string]any
	if err := json.Unmarshal([]byte(cam.AuthData), &auth); err != nil {
		return map[string]any{}
	}
	return auth
}

func stringValue(values map[string]any, key string) string {
	if value, ok := values[key].(string); ok {
		return strings.TrimSpace(value)
	}
	return ""
}

func canonicalCameraType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "generic", "discovered":
		return "rtsp"
	case "http", "mjpeg":
		return "http"
	case "onvig", "onvif":
		return "onvif"
	case "google", "nest":
		return "nest"
	case "ring":
		return "ring"
	case "wyze", "wyze-bridge", "wyzebridge":
		return "wyze"
	case "vico", "vicohome":
		return "vicohome"
	default:
		return strings.ToLower(strings.TrimSpace(value))
	}
}

func isCloudType(camType string) bool {
	switch canonicalCameraType(camType) {
	case "ring", "nest", "vicohome", "wyze":
		return true
	default:
		return false
	}
}

func withBasicAuth(rawURL, username, password string) string {
	rawURL = strings.TrimSpace(rawURL)
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)
	if rawURL == "" || username == "" || password == "" || strings.Contains(rawURL, "@") {
		return rawURL
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return rawURL
	}
	parsed.User = url.UserPassword(username, password)
	return parsed.String()
}

func redactSensitiveSource(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return value
	}
	if strings.HasPrefix(strings.ToLower(value), "ring:") {
		if strings.Contains(value, "?") {
			for _, key := range []string{"refresh_token", "password", "token"} {
				value = redactQueryParam(value, key)
			}
			return value
		}
		return "ring:redacted"
	}
	if parsed, err := url.Parse(value); err == nil && parsed.User != nil {
		parsed.User = url.UserPassword("redacted", "redacted")
		value = parsed.String()
	}
	for _, key := range []string{"refresh_token", "client_secret", "password", "token"} {
		value = redactQueryParam(value, key)
	}
	return value
}

func redactQueryParam(value, key string) string {
	lower := strings.ToLower(value)
	needle := strings.ToLower(key) + "="
	idx := strings.Index(lower, needle)
	for idx >= 0 {
		start := idx + len(needle)
		end := start
		for end < len(value) && value[end] != '&' && value[end] != '\n' && value[end] != ' ' {
			end++
		}
		value = value[:start] + "***" + value[end:]
		lower = strings.ToLower(value)
		nextFrom := start + 3
		if nextFrom >= len(lower) {
			break
		}
		next := strings.Index(lower[nextFrom:], needle)
		if next < 0 {
			break
		}
		idx = nextFrom + next
	}
	return value
}

func cameraToResponse(cam database.Camera) cameraResponse {
	var deletedAt *time.Time
	if cam.DeletedAt.Valid {
		deletedAt = &cam.DeletedAt.Time
	}
	return cameraResponse{
		ID:             cam.ID,
		CreatedAt:      cam.CreatedAt,
		UpdatedAt:      cam.UpdatedAt,
		DeletedAt:      deletedAt,
		Name:           cam.Name,
		URL:            redactSensitiveSource(cam.URL),
		Type:           canonicalCameraType(cam.Type),
		Enabled:        cam.Enabled,
		AIStatus:       cam.AIStatus,
		HasAuth:        cam.HasAuth,
		MotionDetected: cam.MotionDetected,
		MotionAt:       cam.MotionAt,
	}
}

func camerasToResponse(cameras []database.Camera) []cameraResponse {
	resp := make([]cameraResponse, 0, len(cameras))
	for _, cam := range cameras {
		resp = append(resp, cameraToResponse(cam))
	}
	return resp
}

func buildHostSource(cam database.Camera, scheme string, defaultPort string) string {
	auth := cameraAuth(cam)
	host := stringValue(auth, "host")
	if host == "" {
		host = strings.TrimSpace(cam.URL)
	}
	if host == "" {
		return cam.URL
	}
	if strings.Contains(host, "://") {
		return withBasicAuth(host, stringValue(auth, "username"), stringValue(auth, "password"))
	}
	if defaultPort != "" && !strings.Contains(host, ":") {
		host += ":" + defaultPort
	}
	return withBasicAuth(scheme+"://"+host, stringValue(auth, "username"), stringValue(auth, "password"))
}

func buildStreamSource(cam database.Camera) string {
	src := strings.TrimSpace(cam.URL)
	auth := cameraAuth(cam)
	switch canonicalCameraType(cam.Type) {
	case "rtsp", "http":
		return withBasicAuth(src, stringValue(auth, "username"), stringValue(auth, "password"))
	case "onvif":
		if strings.HasPrefix(src, "onvif://") {
			return withBasicAuth(src, stringValue(auth, "username"), stringValue(auth, "password"))
		}
		return buildHostSource(cam, "onvif", "")
	case "ring":
		deviceID := stringValue(auth, "device_id")
		token := unwrapRingToken(stringValue(auth, "refreshToken"))
		if token == "" {
			token = unwrapRingToken(stringValue(auth, "refresh_token"))
		}
		if token == "" {
			return src
		}
		packed, _ := json.Marshal(map[string]string{
			"rt":  token,
			"hid": env("SCRYVEX_RING_HARDWARE_ID", "0774a4ce-c962-5696-90bc-8e3dbe4631d5"),
		})
		encoded := base64.StdEncoding.EncodeToString(packed)
		if deviceID != "" {
			return fmt.Sprintf("ring:?device_id=%s&camera_id=%s&refresh_token=%s",
				url.QueryEscape(deviceID), url.QueryEscape(deviceID), url.QueryEscape(encoded))
		}
		return "ring:" + encoded
	case "nest":
		projectID := stringValue(auth, "project_id")
		deviceID := stringValue(auth, "device_id")
		clientID := stringValue(auth, "client_id")
		clientSecret := stringValue(auth, "client_secret")
		refreshToken := stringValue(auth, "refreshToken")
		if refreshToken == "" {
			refreshToken = stringValue(auth, "refresh_token")
		}
		if projectID == "" || deviceID == "" || clientID == "" || clientSecret == "" || refreshToken == "" {
			return src
		}
		query := url.Values{}
		query.Set("project_id", projectID)
		query.Set("device_id", deviceID)
		query.Set("client_id", clientID)
		query.Set("client_secret", clientSecret)
		query.Set("refresh_token", refreshToken)
		return "nest:?" + query.Encode()
	case "wyze":
		if src != "" && !strings.HasPrefix(src, "wyze://") {
			return withBasicAuth(src, stringValue(auth, "username"), stringValue(auth, "password"))
		}
		bridgeHost := stringValue(auth, "bridge_host")
		streamName := stringValue(auth, "stream_name")
		if bridgeHost != "" && streamName != "" {
			if !strings.Contains(bridgeHost, ":") {
				bridgeHost += ":8554"
			}
			return "rtsp://" + strings.TrimRight(bridgeHost, "/") + "/" + strings.TrimLeft(streamName, "/")
		}
		return src
	case "vicohome":
		command := stringValue(auth, "command")
		if command == "" || strings.Contains(command, "stream_vico") {
			return fmt.Sprintf("exec:/app/scryvex vicostream --name %q#video=h264#killsignal=2#killtimeout=10", cam.Name)
		}
		if strings.HasPrefix(command, "exec:") {
			return command
		}
		return "exec:" + command
	}
	return src
}

func registerInGo2rtc(cam database.Camera) {
	src := buildStreamSource(cam)
	if strings.HasPrefix(src, "cloud://") {
		log.Printf("⚠️ Skipping unresolved cloud source for %s\n", cam.Name)
		return
	}
	if strings.TrimSpace(src) == "" {
		log.Printf("⚠️ Skipping empty stream source for %s\n", cam.Name)
		return
	}
	u := go2rtcAPI() + "?name=" + url.QueryEscape(cam.Name) + "&src=" + url.QueryEscape(src)
	req, err := http.NewRequest(http.MethodPut, u, nil)
	if err != nil {
		log.Printf("⚠️ Error creating go2rtc request for %s: %v\n", cam.Name, err)
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("⚠️ Error registering %s in go2rtc: %v\n", cam.Name, err)
		return
	}
	defer resp.Body.Close()
	log.Printf("✅ go2rtc stream registered: %s (status %d)\n", cam.Name, resp.StatusCode)
}

func deleteFromGo2rtc(name string) {
	u := go2rtcAPI() + "?name=" + url.QueryEscape(name)
	req, err := http.NewRequest(http.MethodDelete, u, nil)
	if err != nil {
		log.Printf("⚠️ Error creating go2rtc DELETE request for %s: %v\n", name, err)
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("⚠️ Error deleting %s from go2rtc: %v\n", name, err)
		return
	}
	defer resp.Body.Close()
	log.Printf("🗑️ go2rtc stream deleted: %s (status %d)\n", name, resp.StatusCode)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func cameraFromInput(input cameraInput) (database.Camera, error) {
	if strings.TrimSpace(input.Name) == "" {
		return database.Camera{}, errors.New("name is required")
	}
	if strings.TrimSpace(input.URL) == "" {
		return database.Camera{}, errors.New("url is required")
	}
	camType := strings.TrimSpace(input.Type)
	if camType == "" {
		camType = "rtsp"
	}
	camType = canonicalCameraType(camType)
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	aiStatus := false
	if input.AIStatus != nil {
		aiStatus = *input.AIStatus
	}
	authData := ""
	if len(input.AuthData) > 0 && string(input.AuthData) != "null" {
		authData = string(input.AuthData)
	}
	return database.Camera{
		Name:     strings.TrimSpace(input.Name),
		URL:      strings.TrimSpace(input.URL),
		Type:     camType,
		Enabled:  enabled,
		AIStatus: aiStatus,
		HasAuth:  input.HasAuth || authData != "",
		AuthData: authData,
	}, nil
}

func sanitizeImportedCamera(row omniCameraRow) (database.Camera, bool) {
	name := strings.TrimSpace(row.Name)
	source := strings.TrimSpace(row.URL)
	if name == "" || source == "" {
		return database.Camera{}, false
	}
	camType := canonicalCameraType(row.Type)
	if camType == "rtsp" {
		lower := strings.ToLower(source)
		switch {
		case strings.HasPrefix(lower, "onvif://"):
			camType = "onvif"
		case strings.HasPrefix(lower, "ring:"):
			camType = "ring"
		case strings.HasPrefix(lower, "nest:"):
			camType = "nest"
		case strings.Contains(lower, "vicohome") || strings.HasPrefix(lower, "exec:"):
			camType = "vicohome"
		}
	}
	return database.Camera{
		Name:     name,
		URL:      source,
		Type:     camType,
		Enabled:  row.Enabled,
		AIStatus: row.AIStatus,
		HasAuth:  row.HasAuth || strings.TrimSpace(row.AuthData) != "" || strings.Contains(source, "@") || isCloudType(camType),
		AuthData: row.AuthData,
	}, true
}

func importOmniCameras(dbPath string) ([]database.Camera, error) {
	dbPath = strings.TrimSpace(dbPath)
	if dbPath == "" {
		dbPath = env("SCRYVEX_OMNI_DB_PATH", "")
	}
	if dbPath == "" {
		return nil, errors.New("db_path or SCRYVEX_OMNI_DB_PATH is required")
	}
	if _, err := os.Stat(dbPath); err != nil {
		return nil, err
	}
	if database.DB == nil {
		return nil, errors.New("database unavailable")
	}

	escapedPath := strings.ReplaceAll(dbPath, "'", "''")
	if err := database.DB.Exec("ATTACH DATABASE '" + escapedPath + "' AS omni_import").Error; err != nil {
		return nil, err
	}
	defer database.DB.Exec("DETACH DATABASE omni_import")

	rows, err := database.DB.Raw(`
		SELECT
			name,
			url,
			COALESCE(type, '') AS type,
			COALESCE(has_auth, 0) AS has_auth,
			COALESCE(enabled, 1) AS enabled,
			COALESCE(ai_status, 0) AS ai_status,
			COALESCE(auth_data, '') AS auth_data
		FROM omni_import.scryvex_cameras
		WHERE deleted_at IS NULL
	`).Rows()
	if err != nil {
		rows, err = database.DB.Raw(`
			SELECT
				name,
				url,
				'' AS type,
				COALESCE(has_auth, 0) AS has_auth,
				1 AS enabled,
				0 AS ai_status,
				'' AS auth_data
			FROM omni_import.scryvex_cameras
			WHERE deleted_at IS NULL
		`).Rows()
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	imported := []database.Camera{}
	for rows.Next() {
		var row omniCameraRow
		if err := rows.Scan(&row.Name, &row.URL, &row.Type, &row.HasAuth, &row.Enabled, &row.AIStatus, &row.AuthData); err != nil {
			return imported, err
		}
		cam, ok := sanitizeImportedCamera(row)
		if !ok {
			continue
		}
		var existing database.Camera
		err := database.DB.Where("name = ? OR url = ?", cam.Name, cam.URL).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return imported, err
		}
		if err := database.DB.Create(&cam).Error; err != nil {
			return imported, err
		}
		imported = append(imported, cam)
		go registerInGo2rtc(cam)
	}
	return imported, nil
}

func serveUI(r chi.Router) {
	dist := env("SCRYVEX_UI_DIST", "ui/dist")
	if _, err := os.Stat(filepath.Join(dist, "index.html")); err != nil {
		return
	}
	distFS := os.DirFS(dist)
	staticFS := http.FS(distFS)
	fileServer := http.FileServer(staticFS)
	r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
		path := strings.TrimPrefix(req.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(distFS, path); err == nil {
			fileServer.ServeHTTP(w, req)
			return
		}
		http.ServeFile(w, req, filepath.Join(dist, "index.html"))
	})
}

func mountGo2rtcProxy(r chi.Router) {
	target, err := url.Parse(env("GO2RTC_PUBLIC_URL", "http://localhost:1984"))
	if err != nil {
		log.Printf("⚠️ Invalid GO2RTC_PUBLIC_URL: %v\n", err)
		return
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	r.Handle("/go2rtc/*", http.StripPrefix("/go2rtc", proxy))
}

func runVicoStream() {
	log.SetOutput(os.Stderr)
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	var camName string
	for i, arg := range os.Args {
		if (arg == "--name" || arg == "-n") && i+1 < len(os.Args) {
			camName = os.Args[i+1]
			break
		}
	}
	if camName == "" {
		log.Fatalln("Error: --name is required for vicostream subcommand")
	}

	dbPath := env("SCRYVEX_DB_PATH", "data/scryvex.db")
	database.InitDB(dbPath)
	if database.DB == nil {
		log.Fatalln("Error: Database connection failed")
	}

	var cam database.Camera
	if err := database.DB.Where("name = ? AND enabled = ?", camName, true).First(&cam).Error; err != nil {
		log.Fatalf("Error finding camera %q: %v\n", camName, err)
	}

	auth := cameraAuth(cam)
	email := stringValue(auth, "email")
	password := stringValue(auth, "password")
	serialNumber := stringValue(auth, "serialNumber")
	if serialNumber == "" {
		serialNumber = stringValue(auth, "serial_number")
	}

	if email == "" || password == "" || serialNumber == "" {
		log.Fatalf("Error: email, password, and serialNumber are required in auth_data for camera %q\n", camName)
	}

	// Try loading cached token from settings table
	var tokenSetting database.Setting
	tokenKey := "vicohome_token_" + camName
	var token string
	if err := database.DB.Where("key = ?", tokenKey).First(&tokenSetting).Error; err == nil {
		token = tokenSetting.Value
	}

	apiClient := vicohome.NewClient()
	var ticket *vicohome.Ticket
	var err error

	if token != "" {
		log.Printf("[vicostream] Trying cached token for %s...", camName)
		ticket, err = apiClient.FetchTicket(token, serialNumber)
		if err != nil {
			log.Printf("[vicostream] Cached token failed/expired: %v. Re-authenticating...\n", err)
			token = ""
		}
	}

	if token == "" {
		log.Printf("[vicostream] Authenticating for %s (%s)...", camName, email)
		token, err = apiClient.Login(email, password)
		if err != nil {
			log.Fatalf("[vicostream] Login failed: %v\n", err)
		}
		// Cache token
		database.DB.Save(&database.Setting{Key: tokenKey, Value: token})
		log.Printf("[vicostream] Login successful, cached token.")

		ticket, err = apiClient.FetchTicket(token, serialNumber)
		if err != nil {
			log.Fatalf("[vicostream] Fetch ticket failed after login: %v\n", err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("[vicostream] received %s, shutting down", sig)
		cancel()
	}()

	peer, err := vicohome.NewPeer(ticket.ICEServers, serialNumber)
	if err != nil {
		log.Fatalf("[vicostream] create peer: %v", err)
	}

	if err := peer.AddTransceivers(); err != nil {
		log.Fatalf("[vicostream] add transceivers: %v", err)
	}

	v := vicohome.NewViewer(peer, cancel)
	sc := vicohome.NewSignalClient(ticket, serialNumber, v)
	v.SetSignaler(sc)

	peer.SetOnTrack(os.Stdout)
	peer.SetOnICECandidate(func(sdpMid string, sdpMLineIndex int, candidate string) {
		sc.SendICECandidate(sdpMid, sdpMLineIndex, candidate)
	})

	if err := sc.Connect(); err != nil {
		log.Fatalf("[vicostream] signal connect: %v", err)
	}

	<-ctx.Done()
	log.Printf("[vicostream] shutting down")
	peer.Close()
	sc.Close()
}

func syncWyzeAndGo2rtc() {
	if database.DB == nil {
		return
	}
	var wyzeCams []database.Camera
	database.DB.Where("type = ? AND enabled = ?", "wyze", true).Find(&wyzeCams)

	type Account struct {
		APIID    string
		APIKey   string
		Password string
	}
	accounts := make(map[string]Account)
	for _, cam := range wyzeCams {
		auth := cameraAuth(cam)
		email := stringValue(auth, "username")
		if email == "" {
			email = stringValue(auth, "email")
		}
		password := stringValue(auth, "password")
		apiID := stringValue(auth, "api_id")
		apiKey := stringValue(auth, "api_key")

		if email != "" && password != "" && apiID != "" && apiKey != "" {
			accounts[email] = Account{
				APIID:    apiID,
				APIKey:   apiKey,
				Password: password,
			}
		}
	}

	go2rtcConfig := env("GO2RTC_CONFIG", "data/go2rtc.yaml")
	if _, err := os.Stat(go2rtcConfig); os.IsNotExist(err) {
		if _, err := os.Stat("addons/scryvex/go2rtc.yaml.example"); err == nil {
			_ = os.MkdirAll(filepath.Dir(go2rtcConfig), 0755)
			data, _ := os.ReadFile("addons/scryvex/go2rtc.yaml.example")
			_ = os.WriteFile(go2rtcConfig, data, 0644)
		}
	}

	data, err := os.ReadFile(go2rtcConfig)
	if err != nil {
		log.Printf("⚠️ Cannot read go2rtc config %s: %v\n", go2rtcConfig, err)
		return
	}

	content := string(data)
	lines := strings.Split(content, "\n")
	var newLines []string
	inWyze := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(line, "wyze:") {
			inWyze = true
			continue
		}
		if inWyze {
			if len(line) > 0 && (line[0] == ' ' || line[0] == '\t' || trimmed == "") {
				continue
			}
			inWyze = false
		}
		newLines = append(newLines, line)
	}

	if len(accounts) > 0 {
		newLines = append(newLines, "wyze:")
		for email, acc := range accounts {
			newLines = append(newLines, fmt.Sprintf("  %s:", email))
			newLines = append(newLines, fmt.Sprintf("    api_id: %q", acc.APIID))
			newLines = append(newLines, fmt.Sprintf("    api_key: %q", acc.APIKey))
			newLines = append(newLines, fmt.Sprintf("    password: %q", acc.Password))
		}
	}

	newContent := strings.Join(newLines, "\n")
	newContent = strings.TrimSpace(newContent) + "\n"

	if err := os.WriteFile(go2rtcConfig, []byte(newContent), 0644); err != nil {
		log.Printf("⚠️ Failed to write go2rtc config: %v\n", err)
		return
	}
	log.Println("✅ go2rtc.yaml updated with Wyze credentials.")

	go func() {
		time.Sleep(1 * time.Second)
		u := strings.TrimRight(env("GO2RTC_PUBLIC_URL", "http://localhost:1984"), "/") + "/api/restart"
		resp, err := http.Post(u, "application/json", nil)
		if err != nil {
			log.Printf("⚠️ Failed to trigger go2rtc restart: %v\n", err)
			return
		}
		defer resp.Body.Close()
		log.Printf("🔄 go2rtc restart triggered (status %d)\n", resp.StatusCode)
	}()
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "vicostream" {
		runVicoStream()
		return
	}

	log.Printf("🚀 Scryvex %s starting...\n", version)

	dbPath := env("SCRYVEX_DB_PATH", "data/scryvex.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatalf("cannot create data directory: %v", err)
	}
	database.InitDB(dbPath)
	database.Migrate()
	syncWyzeAndGo2rtc()

	go func() {
		time.Sleep(3 * time.Second)
		var cameras []database.Camera
		if database.DB != nil {
			database.DB.Where("enabled = ?", true).Find(&cameras)
		}
		for _, cam := range cameras {
			registerInGo2rtc(cam)
		}
	}()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	mountGo2rtcProxy(r)

	r.Route("/api", func(api chi.Router) {
		api.Get("/status", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": version})
		})

		api.Get("/system", func(w http.ResponseWriter, r *http.Request) {
			var mem runtime.MemStats
			runtime.ReadMemStats(&mem)
			writeJSON(w, http.StatusOK, map[string]any{
				"goroutines": runtime.NumGoroutine(),
				"memory_mb":  float64(mem.Alloc) / 1024 / 1024,
			})
		})

		api.Get("/cameras", func(w http.ResponseWriter, r *http.Request) {
			var cameras []database.Camera
			if database.DB != nil {
				database.DB.Where("enabled = ?", true).Find(&cameras)
			}
			writeJSON(w, http.StatusOK, camerasToResponse(cameras))
		})

		api.Get("/cameras/deleted", func(w http.ResponseWriter, r *http.Request) {
			var cameras []database.Camera
			if database.DB != nil {
				database.DB.Unscoped().Where("deleted_at IS NOT NULL").Find(&cameras)
			}
			writeJSON(w, http.StatusOK, camerasToResponse(cameras))
		})

		api.Get("/cameras/providers", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, []map[string]any{
				{"type": "rtsp", "name": "RTSP", "auth": true, "source": "direct"},
				{"type": "http", "name": "HTTP/MJPEG", "auth": true, "source": "direct"},
				{"type": "onvif", "name": "ONVIF", "auth": true, "source": "onvif"},
				{"type": "ring", "name": "Ring", "auth": true, "source": "ring"},
				{"type": "nest", "name": "Google Nest", "auth": true, "source": "nest"},
				{"type": "wyze", "name": "Wyze", "auth": true, "source": "rtsp-bridge"},
				{"type": "vicohome", "name": "VicoHome", "auth": true, "source": "exec"},
			})
		})

		api.Post("/cameras/import/omni", func(w http.ResponseWriter, r *http.Request) {
			var input omniImportInput
			_ = json.NewDecoder(r.Body).Decode(&input)
			imported, err := importOmniCameras(input.DBPath)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			syncWyzeAndGo2rtc()
			writeJSON(w, http.StatusOK, map[string]any{"imported": camerasToResponse(imported), "count": len(imported)})
		})

		api.Post("/cameras", func(w http.ResponseWriter, r *http.Request) {
			var input cameraInput
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
				return
			}
			cam, err := cameraFromInput(input)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if database.DB != nil {
				database.DB.Create(&cam)
			}
			syncWyzeAndGo2rtc()
			go registerInGo2rtc(cam)
			writeJSON(w, http.StatusCreated, cameraToResponse(cam))
		})

		api.Delete("/cameras/{id}", func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "id")
			if database.DB != nil {
				var cam database.Camera
				if err := database.DB.First(&cam, id).Error; err == nil {
					go deleteFromGo2rtc(cam.Name)
					database.DB.Delete(&cam)
					syncWyzeAndGo2rtc()
				}
			}
			writeJSON(w, http.StatusNoContent, nil)
		})

		api.Post("/cameras/{id}/restore", func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "id")
			if database.DB == nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database unavailable"})
				return
			}
			var cam database.Camera
			if err := database.DB.Unscoped().First(&cam, id).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					writeJSON(w, http.StatusNotFound, map[string]string{"error": "camera not found"})
					return
				}
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			database.DB.Unscoped().Model(&cam).Update("deleted_at", nil)
			syncWyzeAndGo2rtc()
			registerInGo2rtc(cam)
			writeJSON(w, http.StatusOK, cameraToResponse(cam))
		})

		api.Post("/cameras/{id}/toggle_ai", func(w http.ResponseWriter, r *http.Request) {
			id, _ := strconv.Atoi(chi.URLParam(r, "id"))
			var cam database.Camera
			if database.DB == nil || database.DB.First(&cam, id).Error != nil {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "camera not found"})
				return
			}
			cam.AIStatus = !cam.AIStatus
			database.DB.Save(&cam)
			writeJSON(w, http.StatusOK, cameraToResponse(cam))
		})

		api.Get("/go2rtc", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, map[string]any{
				"http_port": env("GO2RTC_HTTP_PORT", "1984"),
				"rtsp_port": env("GO2RTC_RTSP_PORT", "8554"),
			})
		})
	})

	serveUI(r)

	port := env("PORT", "1994")
	srv := &http.Server{Addr: ":" + port, Handler: r}

	go func() {
		log.Printf("✅ Server listening on http://0.0.0.0:%s\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("⏳ Shutting down Scryvex gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Server forced to shutdown: %v", err)
	}
	log.Println("👋 Scryvex shutdown complete")
}
