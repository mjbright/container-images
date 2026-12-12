package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
	"unsafe"
)

const (
	// Courtesy of "telnet mapascii.me"
	MAP_ASCII_ART = "static/img/mapascii.txt"

	escape            = "\x1b"
	colour_me_black   = escape + "[0;30m"
	colour_me_red     = escape + "[0;31m"
	colour_me_green   = escape + "[0;32m"
	colour_me_yellow  = escape + "[0;33m"
	colour_me_blue    = escape + "[0;34m"
	colour_me_magenta = escape + "[0;35m"
	colour_me_cyan    = escape + "[0;36m"
	colour_me_white   = escape + "[0;37m"

	colour_me_normal = escape + "[0;0m"
)

var (
	start_time int64 = 0

	message = ""

	isStarted atomic.Bool
	isLive    atomic.Bool
	isReady   atomic.Bool

	NODE_NAME          = getenv("NODE_NAME", "local")
	IMAGE_NAME_VERSION = getenv("IMAGE_NAME_VERSION", "mjbright/k8s-demo:1")
	IMAGE_VERSION      = getenv("IMAGE_VERSION", "1")
	DATE_VERSION       = getenv("DATE_VERSION", "wayback")
	BUILD_INFO         = getenv("BUILD_INFO", "local-build") + "\n"
	logo_base_path     = getenv("PICTURE_PATH_BASE", "static/img.kubernetes/kubernetes")
	logo_path          = logo_base_path + ".txt"

	colour_text = colour_me_white
	text_colour = getenv("PICTURE_COLOUR", "blue")

	listenAddr  string = ":80"
	testModeUrl string = ""
	verbose     bool
	headers     bool

	dieafter int
	die      bool

	live         bool
	liveanddie   bool
	livenessSecs int

	ready         bool
	readyanddie   bool
	readinessSecs int

	started       bool
	startupanddie bool
	startupSecs   int

	version bool

	// Thread-safe Prometheus counters
	metrics_demoapp_requests_200   atomic.Uint64
	metrics_demoapp_requests_500   atomic.Uint64
	metrics_demoapp_response_bytes atomic.Uint64
)

type Content struct {
	Title        string
	Hostname     string
	Hosttype     string
	Message      string
	PNG          string
	UsingImage   string
	NetworkInfo  string
	FormattedReq string
}

func PrettyPrint(args ...any) {
	timeNow := time.Now().Format("2006-01-02 15:04:05")
	caller := "unknown"
	if _, file, line, ok := runtime.Caller(1); ok {
		caller = fmt.Sprintf("%s:%d", filepath.Base(file), line)
	}

	prefix := fmt.Sprintf("[PrettyPrint] %s (%s)", timeNow, caller)
	fmt.Println(prefix)

	if len(args) == 2 {
		if label, ok := args[0].(string); ok {
			fmt.Printf("%s: %s\n\n", label, dumpValue(reflect.ValueOf(args[1]), 0, make(map[uintptr]bool)))
			return
		}
	}

	for i, arg := range args {
		if len(args) > 1 {
			fmt.Printf("[%d] ", i)
		}
		fmt.Println(dumpValue(reflect.ValueOf(arg), 0, make(map[uintptr]bool)))
	}
	fmt.Println()
}

func dumpValue(v reflect.Value, depth int, visited map[uintptr]bool) string {
	if !v.IsValid() {
		return "nil"
	}

	indent := strings.Repeat("  ", depth)
	nextIndent := strings.Repeat("  ", depth+1)

	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return fmt.Sprintf("(%s)(nil)", v.Type())
		}
		ptr := v.Pointer()
		if visited[ptr] {
			return fmt.Sprintf("<cyclic %s @ 0x%x>", v.Type(), ptr)
		}
		visited[ptr] = true
		defer delete(visited, ptr)
		return "&" + dumpValue(v.Elem(), depth, visited)

	case reflect.Interface:
		if v.IsNil() {
			return "nil"
		}
		return dumpValue(v.Elem(), depth, visited)

	case reflect.Struct:
		if v.Type() == reflect.TypeOf(time.Time{}) && v.CanInterface() {
			return v.Interface().(time.Time).Format(time.RFC3339)
		}
		if v.NumField() == 0 {
			return fmt.Sprintf("%s{}", v.Type())
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("%s {\n", v.Type()))
		for i := 0; i < v.NumField(); i++ {
			fieldType := v.Type().Field(i)
			fieldVal := v.Field(i)

			if !fieldVal.CanInterface() && fieldVal.CanAddr() {
				fieldVal = reflect.NewAt(fieldVal.Type(), unsafe.Pointer(fieldVal.UnsafeAddr())).Elem()
			}

			valStr := "<unaddressable unexported>"
			if fieldVal.CanInterface() {
				valStr = dumpValue(fieldVal, depth+1, visited)
			}
			sb.WriteString(fmt.Sprintf("%s%s: %s,\n", nextIndent, fieldType.Name, valStr))
		}
		sb.WriteString(indent + "}")
		return sb.String()

	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return fmt.Sprintf("(%s)(nil)", v.Type())
		}
		if v.Len() == 0 {
			return fmt.Sprintf("%s{}", v.Type())
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("%s [\n", v.Type()))
		for i := 0; i < v.Len(); i++ {
			sb.WriteString(fmt.Sprintf("%s%s,\n", nextIndent, dumpValue(v.Index(i), depth+1, visited)))
		}
		sb.WriteString(indent + "]")
		return sb.String()

	case reflect.Map:
		if v.IsNil() {
			return fmt.Sprintf("(%s)(nil)", v.Type())
		}
		if v.Len() == 0 {
			return fmt.Sprintf("%s{}", v.Type())
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("%s {\n", v.Type()))
		iter := v.MapRange()
		for iter.Next() {
			k := dumpValue(iter.Key(), depth+1, visited)
			val := dumpValue(iter.Value(), depth+1, visited)
			sb.WriteString(fmt.Sprintf("%s%s: %s,\n", nextIndent, k, val))
		}
		sb.WriteString(indent + "}")
		return sb.String()

	case reflect.String:
		return fmt.Sprintf("%q", v.String())

	case reflect.Chan, reflect.Func, reflect.UnsafePointer:
		if v.IsNil() {
			return fmt.Sprintf("(%s)(nil)", v.Type())
		}
		return fmt.Sprintf("(%s)(0x%x)", v.Type(), v.Pointer())

	default:
		if v.CanInterface() {
			return fmt.Sprintf("%v", v.Interface())
		}
		return fmt.Sprintf("<%s>", v.Type())
	}
}

func GetOutboundIP() net.IP {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return net.ParseIP("127.0.0.1")
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP
}

func loadTemplate(filename string) (*template.Template, error) {
	return template.ParseFiles(filename)
}

func CaseInsensitiveContains(s, substr string) bool {
	return strings.Contains(strings.ToUpper(s), strings.ToUpper(substr))
}

func route_echoRequest(w http.ResponseWriter, r *http.Request) {
	respBody := formatRequest(r)
	fmt.Fprintf(w, "%s", respBody)

	metrics_demoapp_requests_200.Add(1)
	metrics_demoapp_response_bytes.Add(uint64(len(respBody)))
}

func formatRequest(r *http.Request) string {
	var request []string

	url := fmt.Sprintf("%v %v %v", r.Method, r.URL, r.Proto)
	request = append(request, url)
	request = append(request, fmt.Sprintf("Host: %v", r.Host))

	for name, headers := range r.Header {
		name = strings.ToLower(name)
		for _, h := range headers {
			request = append(request, fmt.Sprintf("%v: %v", name, h))
		}
	}

	if r.Method == "POST" {
		_ = r.ParseForm()
		request = append(request, "\n")
		request = append(request, r.Form.Encode())
	}

	return strings.Join(request, "\n")
}

// probeHandler returns 200 OK if the atomic flag is true, or 503 otherwise.
func probeHandler(state *atomic.Bool, probeType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if probeType == "started" {
			if state.Load() {
				w.WriteHeader(http.StatusOK)
				fmt.Fprintf(w, "OK: %s\n", probeType)
				return
			}
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, "FAIL: not %s\n", probeType)
			return
		}

		if !isStarted.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, "FAIL: not %s\n", "started")
			return
		}

		if state.Load() {
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, "OK: %s\n", probeType)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprintf(w, "FAIL: not %s\n", probeType)
	}
}

func route_statusCodeTest(w http.ResponseWriter, req *http.Request) {
	num := http.StatusInternalServerError
	w.WriteHeader(num)

	respBody := fmt.Sprintf("\nWriting status code <%d>\n", num)
	fmt.Fprint(w, respBody)

	metrics_demoapp_requests_500.Add(1)
	metrics_demoapp_response_bytes.Add(uint64(len(respBody)))
}

func route_metrics(w http.ResponseWriter, r *http.Request) {
	age := time.Now().Unix() - start_time
	req200 := metrics_demoapp_requests_200.Load()
	req500 := metrics_demoapp_requests_500.Load()
	respBytes := metrics_demoapp_response_bytes.Load()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintf(w, `# HELP demoapp_info Static metadata about the running demoapp instance
# TYPE demoapp_info gauge
demoapp_info{image="%s",version="%s",node="%s"} 1
# HELP demoapp_age The age in seconds of this instance
# TYPE demoapp_age gauge
demoapp_age{image="%s"} %d
# HELP demoapp_requests_total The total number of processed HTTP requests
# TYPE demoapp_requests_total counter
demoapp_requests_total{image="%s",status="200"} %d
demoapp_requests_total{image="%s",status="500"} %d
# HELP demoapp_response_bytes_total The total number of response bytes sent
# TYPE demoapp_response_bytes_total counter
demoapp_response_bytes_total{image="%s"} %d
`,
		IMAGE_NAME_VERSION, IMAGE_VERSION, NODE_NAME,
		IMAGE_NAME_VERSION, age,
		IMAGE_NAME_VERSION, req200,
		IMAGE_NAME_VERSION, req500,
		IMAGE_NAME_VERSION, respBytes,
	)
}

func route_index(w http.ResponseWriter, r *http.Request) {
	log.Printf("[route_index]: Request from '%s' (%s)\n", r.Header.Get("X-Forwarded-For"), r.URL.Path)

	switch text_colour {
	case "black":
		colour_text = colour_me_black
	case "red":
		colour_text = colour_me_red
	case "green":
		colour_text = colour_me_green
	case "yellow":
		colour_text = colour_me_yellow
	case "blue":
		colour_text = colour_me_blue
	case "magenta":
		colour_text = colour_me_magenta
	case "cyan":
		colour_text = colour_me_cyan
	case "white":
		colour_text = colour_me_white
	}

	if readyanddie && isReady.Load() {
		log.Fatal("Dying once ready")
	}

	userAgent := r.Header.Get("User-Agent")
	from := r.RemoteAddr
	fwd := r.Header.Get("X-Forwarded-For")
	formattedRequest := formatRequest(r)
	url := r.URL.Path

	respBody, byteContent, contentType := getResponseBody(url, userAgent, formattedRequest, from, fwd)
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(byteContent)
	}

	metrics_demoapp_requests_200.Add(1)
	metrics_demoapp_response_bytes.Add(uint64(len(respBody) + len(byteContent)))
	fmt.Fprint(w, respBody)
}

func getResponseBody(url string, userAgent string, formattedReq string, from string, fwd string) (string, []byte, string) {
	byteContent := []byte("")
	contentType := ""

	hostName, err := os.Hostname()
	if err != nil {
		hostName = "unknown"
	}

	if url == "/headers" {
		headers = true
	}
	if url == "/no-headers" {
		headers = false
	}

	multilineOP := (url != "/1line") && (url != "/1l") && (url != "/1")

	networkInfo := ""
	if verbose && multilineOP {
		networkInfo = getNetworkInfo()
	}
	if !headers {
		formattedReq = ""
	}

	hostType := ""
	imageInfo := ""
	htmlPageTitle := ""
	msg := ""
	if message != "" {
		msg = "'" + message + "'"
	}

	if IMAGE_NAME_VERSION == "" {
		hostType = "host"
		htmlPageTitle = msg
	} else {
		hostType = "pod"
		imageInfo = "[" + IMAGE_NAME_VERSION + "]"
		htmlPageTitle = msg + " " + imageInfo
	}

	if CaseInsensitiveContains(userAgent, "wget") ||
		CaseInsensitiveContains(userAgent, "curl") ||
		CaseInsensitiveContains(userAgent, "http") ||
		CaseInsensitiveContains(userAgent, "links") ||
		CaseInsensitiveContains(userAgent, "lynx") {
		contentType = "text/txt"

		currentLogoPath := logo_base_path + ".txt"
		retStr := formattedReq

		if url == "/map" || url == "/MAP" {
			byteContent, _ = os.ReadFile(MAP_ASCII_ART)
		} else if multilineOP {
			byteContent, _ = os.ReadFile(currentLogoPath)
		}

		myIP := GetOutboundIP()
		d := " "
		if multilineOP {
			d = "\n"
		}

		if fwd != "" {
			fwd = " [" + fwd + "]"
		}

		NODE_INFO := ""
		if NODE_NAME != "" && hostType == "pod" {
			NODE_INFO = "[host " + NODE_NAME + "] "
		}

		// Use local copy so /1line does not permanently wipe global BUILD_INFO
		buildInfo := BUILD_INFO
		if !multilineOP {
			buildInfo = ""
		}

		p1 := fmt.Sprintf("%s%s%s %s%s@%s%s "+"%simage%s%s "+"[getResponseBody] Request from %s%s"+"%s%s"+"%s",
			buildInfo, NODE_INFO,
			hostType, colour_me_yellow, hostName, myIP, colour_me_normal,
			colour_text, colour_me_normal, imageInfo,
			from, fwd,
			networkInfo, d,
			msg)

		retStr = retStr + p1
		if !multilineOP {
			retStr += "\n"
		}

		return retStr, byteContent, contentType
	}

	currentLogoPath := logo_base_path + ".png"
	templateFile := "templates/index.html.tmpl"

	tmpl, err := loadTemplate(templateFile)
	if err != nil {
		log.Printf("error loading template from %s: %s\n", templateFile, err)
		return "", []byte(""), contentType
	}

	cnt := &Content{
		Title:        htmlPageTitle,
		Hosttype:     hostType,
		Hostname:     hostName,
		Message:      message,
		PNG:          currentLogoPath,
		UsingImage:   imageInfo,
		NetworkInfo:  networkInfo,
		FormattedReq: formattedReq,
	}

	var tpl bytes.Buffer
	_ = tmpl.Execute(&tpl, cnt)

	return tpl.String(), byteContent, contentType
}

func getNetworkInfo() string {
	ret := "\nNetwork interfaces:\n"

	ifaces, _ := net.Interfaces()
	for _, i := range ifaces {
		addrs, _ := i.Addrs()
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			ret = fmt.Sprintf("%sip %s", ret, ip.String())
		}
	}
	ret = fmt.Sprintf("%s\nListening on port %s", ret, listenAddr)
	return ret
}

func route_ping(w http.ResponseWriter, r *http.Request) {
	respBody := fmt.Sprintf("route_ping: hello %s\n", r.RemoteAddr)

	metrics_demoapp_requests_200.Add(1)
	metrics_demoapp_response_bytes.Add(uint64(len(respBody)))
	_, _ = w.Write([]byte(respBody))
}

func route_showVersion(w http.ResponseWriter, r *http.Request) {
	respBody := fmt.Sprintf("version: %s [%s]\nplatform: %s/%s\n",
		DATE_VERSION, IMAGE_NAME_VERSION, runtime.GOOS, runtime.GOARCH)

	metrics_demoapp_requests_200.Add(1)
	metrics_demoapp_response_bytes.Add(uint64(len(respBody)))
	_, _ = w.Write([]byte(respBody))
}

func getenv(key, default_value string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		value = default_value
	}
	return value
}

func completeProbe(probeType string) {
	label := "ERROR-UNKNOWN"
	url := "/"
	switch probeType {
	case "started":
		label = "Startup"
		url = "/startz"
		isStarted.Store(true)
		if startupanddie {
			log.Fatalf("[TIMER] %s complete: exiting due to --Startupanddie", label)
		}
	case "ready":
		label = "Readiness"
		url = "/readyz"
		isReady.Store(true)
	case "live":
		label = "Liveness"
		url = "/healthz"
		isLive.Store(true)
		if liveanddie {
			log.Fatalf("[TIMER] %s complete: exiting due to --Liveanddie", label)
		}
	}

	log.Printf("[TIMER] %s complete: %s -> 200 OK\n", label, url)
}

func main() {
	start_time = time.Now().Unix()

	isStarted.Store(false)
	isLive.Store(false)
	isReady.Store(false)

	f := flag.NewFlagSet("flag", flag.ExitOnError)

	f.BoolVar(&verbose, "verbose", false, "verbose (false)")
	f.BoolVar(&verbose, "v", false, "verbose (false)")

	f.StringVar(&listenAddr, "listen", listenAddr, "listen address")
	f.StringVar(&listenAddr, "l", listenAddr, "listen address")
	f.StringVar(&listenAddr, "port", listenAddr, "listen port (address)")
	f.StringVar(&listenAddr, "p", listenAddr, "listen port (address)")

	f.BoolVar(&die, "die", false, "die before live (false)")
	f.IntVar(&dieafter, "dieafter", -1, "die after N seconds (NEVER)")

	f.BoolVar(&startupanddie, "Startupanddie", false, "die once started (false)")
	f.IntVar(&startupSecs, "Startup", 0, "startup delay (0 sec)")
	f.IntVar(&startupSecs, "S", 0, "startup delay (0 sec)")

	f.BoolVar(&liveanddie, "Liveanddie", false, "die once live (false)")
	f.IntVar(&livenessSecs, "Live", 0, "liveness delay (0 sec)")
	f.IntVar(&livenessSecs, "L", 0, "liveness delay (0 sec)")

	f.BoolVar(&readyanddie, "Readyanddie", false, "die once ready (false)")
	f.IntVar(&readinessSecs, "Ready", 0, "readiness delay (0 sec)")
	f.IntVar(&readinessSecs, "R", 0, "readiness delay (0 sec)")

	f.StringVar(&message, "message", "", "message")
	f.BoolVar(&version, "version", false, "Show version and exit")

	f.BoolVar(&headers, "headers", false, "show headers (false)")
	f.BoolVar(&headers, "h", false, "show headers (false)")

	if getenv("CLI_ARGS", "") != "" {
		cli_args := getenv("CLI_ARGS", "")
		a_cli_args := strings.Fields(cli_args)
		_ = f.Parse(a_cli_args)
	} else {
		_ = f.Parse(os.Args[1:])
	}

	if verbose {
		fmt.Printf("-- I'm feeling verbose ...\n")
		fmt.Printf("-- verbose=%v...\n", verbose)
		PrettyPrint("flags", f)
		fmt.Printf("-- flag=%v\n", f)
	}

	if !strings.Contains(listenAddr, ":") {
		if strings.Contains(listenAddr, ".") {
			listenAddr = listenAddr + ":80"
		} else {
			listenAddr = ":" + listenAddr
		}
	}

	if verbose || version {
		log.Printf("%s Version: %s Platform: %s/%s\n", os.Args[0], DATE_VERSION, runtime.GOOS, runtime.GOARCH)
		if version {
			os.Exit(0)
		}
		log.Printf("%s\n", strings.Join(os.Args, " "))
	}

	if die {
		log.Fatal("Dying at beginning")
	}

	if dieafter > 0 {
		time.AfterFunc(time.Duration(dieafter)*time.Second, func() {
			log.Fatalf("Dying after %d seconds (--dieafter)", dieafter)
		})
	}

	mux := http.NewServeMux()
	startDuration := time.Duration(startupSecs) * time.Second
	liveDuration := time.Duration(livenessSecs) * time.Second
	readyDuration := time.Duration(readinessSecs) * time.Second

	scheduleReadinessAndLiveness := func() {
		if livenessSecs == 0 {
			completeProbe("live")
		} else {
			time.AfterFunc(liveDuration, func() { completeProbe("live") })
		}

		if readinessSecs == 0 {
			completeProbe("ready")
		} else {
			time.AfterFunc(readyDuration, func() { completeProbe("ready") })
		}
	}

	if startupSecs == 0 {
		completeProbe("started")
		scheduleReadinessAndLiveness()
	} else {
		time.AfterFunc(startDuration, func() {
			completeProbe("started")
			scheduleReadinessAndLiveness()
		})
	}

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	mux.HandleFunc("/", route_index)
	mux.HandleFunc("/test", route_statusCodeTest)
	mux.HandleFunc("/metrics", route_metrics)

	mux.HandleFunc("/startz", probeHandler(&isStarted, "started"))
	mux.HandleFunc("/readyz", probeHandler(&isReady, "ready"))
	mux.HandleFunc("/healthz", probeHandler(&isLive, "alive"))

	mux.HandleFunc("/version", route_showVersion)

	mux.HandleFunc("/echo", route_echoRequest)
	mux.HandleFunc("/ECHO", route_echoRequest)

	mux.HandleFunc("/ping", route_ping)
	mux.HandleFunc("/PING", route_ping)

	mux.HandleFunc("/MAP", route_index)
	mux.HandleFunc("/map", route_index)

	if verbose {
		log.Printf("Default ascii art <%s>\n", logo_path)
	}

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "HOST"
	}

	if NODE_NAME == "" {
		log.Printf("[%s]: Now listening on port %s\n", hostname, listenAddr)
	} else {
		log.Printf("[host:%s cont:%s]: Now listening on port %s\n", NODE_NAME, hostname, listenAddr)
	}
	if err := http.ListenAndServe(listenAddr, mux); err != nil {
		log.Fatalf("error serving: %s", err)
	}
}
