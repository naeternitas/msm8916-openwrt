package main

import (
	"fmt"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestKeys(t *testing.T) {
	t0 := time.Unix(1000, 0)
	at := func(ms int) time.Time { return t0.Add(time.Duration(ms) * time.Millisecond) }
	u := &ui{}
	u.wake(t0)
	press := func(a, b int) { u.key(true, at(a), 8); u.tick(at(a+50), 15*time.Second); u.key(false, at(b), 8) }
	press(100, 200)
	press(300, 400) // a quick double press only pages twice
	if u.idx != 2 {
		t.Fatalf("idx %d, want 2", u.idx)
	}
	u.tick(at(20000), 15*time.Second)
	if u.awake {
		t.Fatal("should sleep")
	}
	press(21000, 21100)
	if !u.awake || u.idx != 2 {
		t.Fatalf("waking press must not page: awake=%v idx=%d", u.awake, u.idx)
	}
	press(22000, 23500) // hold and release: cancelled, no page change
	if u.idx != 2 {
		t.Fatal("cancelled hold changed the page")
	}
	u.key(true, at(30000), 8)
	if h := u.tick(at(33000), 15*time.Second); h < holdOff {
		t.Fatal("hold not reported")
	}
	u.key(false, at(33100), 8)
	for i := 0; i < 6; i++ {
		press(34000+i*300, 34100+i*300)
	}
	if u.idx != 0 {
		t.Fatalf("no wrap: %d", u.idx)
	}
	u.tick(at(9e6), 0)
	if !u.awake {
		t.Fatal("sleep 0 = never")
	}
}

func TestCall(t *testing.T) {
	now := time.Now()
	callFile = filepath.Join(t.TempDir(), "call.json")
	if readCall(now).State != "" {
		t.Fatal("no file")
	}
	os.WriteFile(callFile, []byte(`{"state":"ringing-in","number":"+998901112233","since":1}`), 0o600)
	c := readCall(now)
	if !c.ringing() || c.Number != "+998901112233" {
		t.Fatalf("%+v", c)
	}
	if readCall(now.Add(time.Minute)).State != "" {
		t.Fatal("stale call shown")
	}
	u := &ui{overlay: true}
	u.wake(now)
	u.key(true, now, 8)
	u.key(false, now.Add(100*time.Millisecond), 8)
	if u.idx != 0 || !u.dismissed {
		t.Fatal("a press must put the call away, not page")
	}
	if dir := os.Getenv("LCD_PREVIEW_DIR"); dir != "" {
		for i, s := range []string{"ringing-in", "active", "waiting", "dialing"} {
			f, _ := os.Create(filepath.Join(dir, fmt.Sprintf("call-%d.png", i)))
			png.Encode(f, renderCall(callState{s, "+998901234567", now.Unix() - 83}, now, 128, 128))
			f.Close()
		}
	}
}

func TestBoot(t *testing.T) {
	all := bootState{true, true, true}
	if string(renderBoot(1, bootState{}, 128, 128).Pix) == string(renderBoot(1, all, 128, 128).Pix) {
		t.Fatal("the icons do not change")
	}
	if dir := os.Getenv("LCD_PREVIEW_DIR"); dir != "" {
		for i := 0; i < 66; i++ {
			s := float64(i) * 0.11
			f, _ := os.Create(filepath.Join(dir, fmt.Sprintf("boot-%02d.png", i)))
			png.Encode(f, renderBoot(s, bootState{s > 2, s > 4, s > 5.6}, 128, 128))
			f.Close()
		}
	}
}

func TestKeyEvent(t *testing.T) {
	ev := make([]byte, 24)
	ev[16], ev[18], ev[20] = 1, 116, 1
	if d, ok := keyEvent(ev); !d || !ok {
		t.Fatal("press")
	}
	ev[20] = 2
	if _, ok := keyEvent(ev); ok {
		t.Fatal("autorepeat")
	}
	if _, ok := keyEvent(make([]byte, 24)); ok {
		t.Fatal("sync event")
	}
}

func TestParsers(t *testing.T) {
	m, ok := parseMM(`{"modem":{"3gpp":{"operator-name":"Ucell","registration-state":"home"},"generic":{"state":"connected","access-technologies":["lte"],"signal-quality":{"recent":"yes","value":"67"}}}}`)
	if !ok || m.operator != "Ucell" || m.signal != 67 || m.tech != "lte" || m.reg != "home" {
		t.Fatalf("%+v", m)
	}
	if _, ok := parseMM(""); ok {
		t.Fatal("empty")
	}
	parseSignal("LTE:\n\tRSSI: '-66 dBm'\n\tRSRQ: '-10 dB'\n\tRSRP: '-95 dBm'\n\tSNR: '12.4 dB'\n", &m)
	if m.rsrp != -95 || m.rsrq != -10 || m.snr != 12.4 {
		t.Fatalf("%+v", m)
	}
	c := parseCell("Intrafrequency LTE Info\n\tTracking Area Code: '2173'\n\tGlobal Cell ID: '243212812'\n\tEUTRA Absolute RF Channel Number: '1650' (E-UTRA band 3: 1800+)\n\tServing Cell ID: '31'\n\tCell [0]:\n\t\tPhysical Cell ID: '31'\n\tCell [1]:\n\t\tPhysical Cell ID: '77'\nLTE Timing Advance: 'unavailable'\n")
	if !c.Have || c.Neighbours != 1 || c.Serving.EARFCN != 1650 || c.Serving.TimingAdvanceU != -1 || c.Serving.PCI != 31 {
		t.Fatalf("%+v", c)
	}
	if b, f := lteBand(1650); b != 3 || f != 1850 {
		t.Fatal(b, f)
	}
	rt := "Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\t\tMTU\tWindow\tIRTT\nphy0-sta0\t00000000\t0100A8C0\t0003\t0\t0\t100\t00000000\t0\t0\t0\nwwan0\t00000000\t01020304\t0003\t0\t0\t50\t00000000\t0\t0\t0\nbr-lan\t0001A8C0\t00000000\t0001\t0\t0\t0\t00FFFFFF\t0\t0\t0\n"
	if r := defaultRoute(rt); r != "wwan0" {
		t.Fatal(r)
	}
	s, k, e, h := parseWireless("wireless.radio0=wifi-device\nwireless.sta=wifi-iface\nwireless.sta.device='radio0'\nwireless.sta.mode='sta'\nwireless.sta.ssid='Up'\nwireless.ap=wifi-iface\nwireless.ap.device='radio0'\nwireless.ap.mode='ap'\nwireless.ap.ssid='It'\\''s'\nwireless.ap.key='a;b'\nwireless.ap.encryption='sae-mixed'\n")
	if s != "It's" || k != "a;b" || e != "sae-mixed" || h {
		t.Fatal(s, k, e, h)
	}
	a, err := parseAQI([]byte(`{"utc_offset_seconds":18000,"current":{"time":"2026-12-21T21:00","us_aqi":142,"us_aqi_pm2_5":142,"us_aqi_pm10":60,"pm2_5":52.1,"pm10":74}}`))
	if err != nil || a.AQI != 142 || a.At.Format("15:04") != "21:00" {
		t.Fatal(a, err)
	}
	if _, err := parseAQI(nil); err == nil {
		t.Fatal("empty AQI")
	}
	if z := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).In(parseZone("+0500\n")).Hour(); z != 5 {
		t.Fatal(z)
	}
	if len(parsePages("clock bogus signal")) != 2 || len(parsePages("")) != 8 {
		t.Fatal("pages")
	}
}

func TestFrame(t *testing.T) {
	c := color.RGBA{200, 100, 50, 255}
	if pixelBytes(c, false) != [4]byte{200, 100, 50, 0} || pixelBytes(c, true) != [4]byte{50, 100, 200, 0} {
		t.Fatal("order")
	}
	cv := newCanvas(128, 128)
	cv.SetRGBA(3, 5, c)
	for rot, p := range map[int][2]int{0: {3, 5}, 90: {122, 3}, 180: {124, 122}, 270: {5, 124}} {
		b := frame(cv.RGBA, 128, 128, 512, rot, false)
		if b[p[1]*512+p[0]*4] != 200 {
			t.Errorf("rotation %d", rot)
		}
	}
}

func TestRender(t *testing.T) {
	now := time.Date(2026, 12, 21, 21, 45, 0, 0, time.UTC)
	ok := lcdData{Present: true, Operator: "Operator", Tech: "lte", Registration: "home", Uplink: "wwan0", Signal: 78, RSRP: -88, RSRQ: -10, SNR: 14, BattPct: 82, Charging: true, OnUSB: true, TempC: 52, DownBps: 4.2e6 / 8, UpBps: 630e3 / 8, LANIP: "192.168.1.1", WANIP: "10.120.33.7", Clients: 3, CPUPct: 21, MemUsed: 168 << 20, MemTotal: 370 << 20, DiskUsed: 240 << 20, DiskTotal: 2900 << 20, CPUMHz: 800, CPUMaxMHz: 800, Now: now,
		Wifi: lcdWifiState{SSID: "MyWiFi", Code: wifiQRCode(wifiQRText("MyWiFi", "example-pass", "psk2", false))},
		AQI:  lcdAQIState{City: "Tashkent", AQI: 142, PM25: 52, PM10: 74, SubPM25: 142, SubPM10: 60, At: now},
		Cell: lcdCellState{Have: true, Neighbours: 2, Serving: lteCell{TAC: 2173, CI: 243212812, PCI: 31, EARFCN: 1650, TimingAdvanceU: 6}}}
	none := lcdData{Signal: -1, BattPct: -1, Clients: -1, Now: now, RSRP: math.NaN(), RSRQ: math.NaN(), SNR: math.NaN()}
	dir := os.Getenv("LCD_PREVIEW_DIR")
	for n, d := range map[string]lcdData{"ok": ok, "none": none} {
		for p := 0; p < lcdPages; p++ {
			img := lcdRender(d, p, 128, 128)
			if dir != "" {
				f, _ := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%d.png", n, p)))
				png.Encode(f, img)
				f.Close()
			}
		}
	}
	if dir != "" {
		f, _ := os.Create(filepath.Join(dir, "hold.png"))
		png.Encode(f, lcdRenderPowerOff(0.6, "Hold to power off", 128, 128))
		f.Close()
	}
}

func TestLockDashboardsIsExclusive(t *testing.T) {
	lockFile = filepath.Join(t.TempDir(), "ufi-lcd.lock")
	if err := lockDashboards(); err != nil {
		t.Fatalf("first lock: %v", err)
	}
	// a second holder (a new descriptor on the same file) must be refused while the first one lives
	f, err := os.OpenFile(lockFile, os.O_RDWR, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
		t.Fatal("the second flock succeeded: the dashboards lock is not held")
	}
	dashLock.Close()
	dashLock = nil
}

func TestReadCallFromIMSFile(t *testing.T) {
	dir := t.TempDir()
	callFile = filepath.Join(dir, "call.json")
	imsCallFile = filepath.Join(dir, "call-ims.json")
	os.WriteFile(imsCallFile, []byte(`{"state":"active","number":"+1","since":5}`), 0o600)
	if c := readCall(time.Now()); c.State != "active" || c.Number != "+1" {
		t.Fatalf("imsd call not read: %+v", c)
	}
	os.WriteFile(callFile, []byte(`{"state":"ringing-in","number":"+2","since":6}`), 0o600)
	if c := readCall(time.Now()); c.State != "ringing-in" {
		t.Fatalf("the ufi-voiced call must win: %+v", c)
	}
}
