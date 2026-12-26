// Command fakeark stands in for ArkAscendedServer.exe, so the manager can be tried
// without the 11 GB download. Build it for Windows to exercise Proton too.
package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	mu   sync.Mutex
	file *os.File
	chat []string
)

func logf(f string, a ...any) {
	mu.Lock()
	defer mu.Unlock()
	fmt.Fprintf(file, "[%s]%s\r\n", time.Now().UTC().Format("2006.01.02-15.04.05:000"), fmt.Sprintf(f, a...))
}

func main() {
	exe, _ := os.Executable()
	saved := filepath.Join(filepath.Dir(exe), "..", "..", "Saved")
	os.MkdirAll(filepath.Join(saved, "Logs"), 0o755)
	logPath := filepath.Join(saved, "Logs", "ShooterGame.log")
	os.Rename(logPath, filepath.Join(saved, "Logs", "ShooterGame-backup.log"))
	var err error
	if file, err = os.Create(logPath); err != nil {
		panic(err)
	}
	args := strings.Join(os.Args[1:], " ")
	logf("Commandline: %s", args)
	ini, _ := os.ReadFile(filepath.Join(saved, "Config", "WindowsServer", "GameUserSettings.ini"))
	find := func(re, s string) string {
		if m := regexp.MustCompile(re).FindStringSubmatch(s); m != nil {
			return strings.TrimSpace(m[1])
		}
		return ""
	}
	password := find(`ServerAdminPassword=(.*)`, string(ini))
	dynamic := find(`CustomDynamicConfigUrl="?([^"\r\n]*)`, string(ini))
	world := find(`^(\w+)\?`, args)
	if strings.Contains(args, "-crash") {
		logf("Fatal error!")
		os.Exit(3)
	}
	time.Sleep(3 * time.Second)
	ln, err := net.Listen("tcp", ":"+find(`RCONPort=(\d+)`, args))
	if err != nil {
		logf("RCON failed: %v", err)
		os.Exit(1)
	}
	logf(`Server: "%s" has successfully started!`, find(`SessionName=(.*)`, string(ini)))
	// The real server answers RCON a while before players can join.
	time.AfterFunc(6*time.Second, func() { logf("Server has completed startup and is now advertising for join") })
	save := func() {
		dir := filepath.Join(saved, "SavedArks", world)
		os.MkdirAll(dir, 0o755)
		os.WriteFile(filepath.Join(dir, world+".ark"), []byte(time.Now().String()), 0o644)
		logf("World saved")
	}
	run := func(cmd string) string {
		verb, rest, _ := strings.Cut(cmd, " ")
		logf("RCON: %s", cmd)
		switch strings.ToLower(verb) {
		case "listplayers":
			if b, err := os.ReadFile(filepath.Join(saved, "players.txt")); err == nil {
				return string(b)
			}
			return "No Players Connected"
		case "saveworld":
			save()
			return "World Saved"
		case "doexit":
			go func() { time.Sleep(500 * time.Millisecond); logf("Exiting"); os.Exit(0) }()
			return "Exiting..."
		case "getchat":
			b, _ := os.ReadFile(filepath.Join(saved, "chat.txt"))
			os.Remove(filepath.Join(saved, "chat.txt"))
			mu.Lock()
			out := string(b) + strings.Join(chat, "\n")
			chat = nil
			mu.Unlock()
			return out
		case "serverchat":
			mu.Lock()
			chat = append(chat, "SERVER: "+rest)
			mu.Unlock()
		case "forceupdatedynamicconfig":
			res, err := http.Get(dynamic)
			if err != nil {
				logf("Dynamic config failed: %v", err)
				break
			}
			b, _ := io.ReadAll(res.Body)
			res.Body.Close()
			logf("Dynamic config %s: %s", res.Status, strings.ReplaceAll(string(b), "\n", " "))
		}
		return "Server received, But no response!!"
	}
	if site := find(`WebsiteURL="?([^"\r\n]*)`, string(ini)); site != "" && strings.Contains(args, "1878739") {
		go report(site+"/api/mod?server="+find(`ServerID=(.*)`, string(ini)), find(`ServerSecret=(.*)`, string(ini)), world, saved)
	}
	if url := find(`AdminListURL="?([^"\r\n]*)`, string(ini)); url != "" {
		go admins(url)
	}
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go serve(c, password, run)
	}
}

// admins fetches the admin list the way the game does, only more often.
func admins(url string) {
	for ; ; time.Sleep(10 * time.Second) {
		head, err := http.Head(url)
		if err != nil {
			logf("Admin list failed: %v", err)
			continue
		}
		head.Body.Close()
		res, err := http.Get(url)
		if err != nil {
			logf("Admin list failed: %v", err)
			continue
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		logf("Admin list %s then %s: %q", head.Status, res.Status, b)
	}
}

// report walks the online players around the map, in the way the tracker mod posts them.
func report(url, secret, world, saved string) {
	post := func(text string) {
		res, err := http.Post(url, "text/plain", strings.NewReader("K|"+secret+"~"+text))
		if err != nil {
			logf("Map report failed: %v", err)
			return
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		logf("Map report %s: %s", res.Status, b)
	}
	post("Q|1~")
	for n := 0; ; n++ {
		text := "V|1|" + world + "~"
		b, _ := os.ReadFile(filepath.Join(saved, "players.txt"))
		for i, id := range regexp.MustCompile(`[0-9a-f]{32}`).FindAllString(string(b), -1) {
			a := float64(n)/40 + float64(i)*2.1
			text += fmt.Sprintf("P|%s|123456|X=%.1f Y=%.1f Z=5000.0~", id, 180000*math.Cos(a), 150000*math.Sin(a))
		}
		post(text)
		time.Sleep(3 * time.Second)
	}
}

func serve(c net.Conn, password string, run func(string) string) {
	defer c.Close()
	send := func(id, kind int32, body string) {
		b := binary.LittleEndian.AppendUint32(nil, uint32(len(body)+10))
		b = binary.LittleEndian.AppendUint32(b, uint32(id))
		b = binary.LittleEndian.AppendUint32(b, uint32(kind))
		c.Write(append(append(b, body...), 0, 0))
	}
	ok := false
	for {
		var n uint32
		if binary.Read(c, binary.LittleEndian, &n) != nil || n < 10 || n > 1<<16 {
			return
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(c, b); err != nil {
			return
		}
		id, kind, body := int32(binary.LittleEndian.Uint32(b)), binary.LittleEndian.Uint32(b[4:]), string(b[8:n-2])
		switch {
		case kind == 3 && body == password:
			ok = true
			send(id, 2, "")
		case kind == 3:
			send(-1, 2, "")
		case ok:
			send(id, 0, run(body))
		default:
			return
		}
	}
}
