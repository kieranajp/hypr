// hdr-wallpaper shows a PQ (BT.2100) PNG as an HDR layer on one output.
//
//	hdr-wallpaper [-output DP-3] image.png
//
// DMS draws wallpapers as untagged sRGB, so PQ images look washed out there.
// Qt can make an HDR10 Vulkan swapchain, but NVIDIA's driver never tells
// Hyprland about the colour space. So this talks Wayland directly: one 10-bit
// shm buffer, tagged BT.2020 PQ through wp_color_manager_v1, and then it idles.
//
// It sits on the bottom layer, above DMS's wallpaper, and ignores input so
// clicks still reach DMS. Started and stopped by scripts/hdr-wallpaper.sh.
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"net"
	"os"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"
)

const (
	xrgb2101010 = 0x30335258 // DRM fourcc XR30, as wl_shm uses it

	primariesBT2020  = 6
	tfPQ             = 11
	intentPerceptual = 0
)

// errGone means the output isn't there (unplugged, KVM); worth retrying.
var errGone = errors.New("output gone")

var le = binary.LittleEndian

// frame is the packed image in a shareable file.
type frame struct {
	f       *os.File
	w, h    int
	maxNits uint32
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("hdr-wallpaper: ")
	output := flag.String("output", "DP-3", "output to draw on")
	layer := flag.Uint("layer", 1, "layer: 0 background, 1 bottom, 2 top, 3 overlay")
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	fr, err := load(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	debug.FreeOSMemory() // the decoded PNG is ~66MB we no longer need

	for {
		if err := show(fr, *output, uint32(*layer)); !errors.Is(err, errGone) {
			log.Fatal(err)
		}
		time.Sleep(2 * time.Second)
	}
}

func load(path string) (*frame, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// cICP: primaries 9 (BT.2020), transfer 16 (PQ). Anything else would be
	// shown with the wrong colours, so refuse it.
	if i := bytes.Index(data[:min(len(data), 4096)], []byte("cICP")); i < 0 || data[i+4] != 9 || data[i+5] != 16 {
		return nil, fmt.Errorf("%s is not tagged as BT.2020 PQ", path)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	src, ok := img.(*image.RGBA64)
	if !ok {
		return nil, fmt.Errorf("%s: want 16-bit RGB without alpha, got %T", path, img)
	}

	w, h := src.Rect.Dx(), src.Rect.Dy()
	buf := make([]byte, w*h*4)
	var peak uint16
	for i := range w * h {
		p := src.Pix[i*8:]
		r, g, b := binary.BigEndian.Uint16(p), binary.BigEndian.Uint16(p[2:]), binary.BigEndian.Uint16(p[4:])
		peak = max(peak, r, g, b)
		le.PutUint32(buf[i*4:], to10(r)<<20|to10(g)<<10|to10(b))
	}

	f, err := os.CreateTemp(os.Getenv("XDG_RUNTIME_DIR"), "hdr-wallpaper-")
	if err != nil {
		return nil, err
	}
	os.Remove(f.Name())
	if _, err := f.Write(buf); err != nil {
		return nil, err
	}
	return &frame{f, w, h, uint32(math.Ceil(pqToNits(float64(peak) / 65535)))}, nil
}

func to10(v uint16) uint32 { return (uint32(v)*1023 + 32767) / 65535 }

// pqToNits is the SMPTE ST 2084 EOTF.
func pqToNits(v float64) float64 {
	const m1, m2 = 2610.0 / 16384, 2523.0 / 32
	const c1, c2, c3 = 3424.0 / 4096, 2413.0 / 128, 2392.0 / 128
	p := math.Pow(v, 1/m2)
	return 10000 * math.Pow(max(p-c1, 0)/(c2-c3*p), 1/m1)
}

// conn is just enough of a Wayland client.
type conn struct {
	*net.UnixConn
	last uint32
}

func (c *conn) id() uint32 { c.last++; return c.last }

// send marshals uint32, int and string arguments; fd is passed if >= 0.
func (c *conn) send(fd int, obj uint32, op uint16, args ...any) error {
	m := make([]byte, 8)
	for _, a := range args {
		switch a := a.(type) {
		case uint32:
			m = le.AppendUint32(m, a)
		case int:
			m = le.AppendUint32(m, uint32(int32(a)))
		case string:
			m = le.AppendUint32(m, uint32(len(a)+1))
			m = append(m, a...)
			m = append(m, make([]byte, 4-len(a)%4)...)
		default:
			panic(fmt.Sprintf("bad argument type %T", a))
		}
	}
	le.PutUint32(m, obj)
	le.PutUint32(m[4:], uint32(len(m))<<16|uint32(op))
	var oob []byte
	if fd >= 0 {
		oob = syscall.UnixRights(fd)
	}
	_, _, err := c.WriteMsgUnix(m, oob, nil)
	return err
}

func (c *conn) recv() (obj uint32, op uint16, body []byte, err error) {
	var h [8]byte
	if err = readFull(c, h[:]); err != nil {
		return
	}
	obj = le.Uint32(h[:])
	v := le.Uint32(h[4:])
	op = uint16(v)
	body = make([]byte, v>>16-8)
	err = readFull(c, body)
	if err == nil && obj == 1 && op == 0 { // wl_display.error
		err = fmt.Errorf("protocol error on object %d, code %d: %s", le.Uint32(body), le.Uint32(body[4:]), str(body[8:]))
	}
	return
}

func readFull(c *conn, b []byte) error {
	for len(b) > 0 {
		n, err := c.Read(b)
		if err != nil {
			return err
		}
		b = b[n:]
	}
	return nil
}

func str(b []byte) string { return string(b[4 : 4+le.Uint32(b)-1]) }

// show draws the frame and blocks until the layer is closed or the
// connection drops.
func show(fr *frame, output string, layer uint32) error {
	sock := os.Getenv("WAYLAND_DISPLAY")
	if !filepath.IsAbs(sock) {
		sock = filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), sock)
	}
	uc, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		return err
	}
	defer uc.Close()
	c := &conn{uc, 1}

	// Requests. Write errors surface as read errors below.
	req := func(obj uint32, op uint16, args ...any) { c.send(-1, obj, op, args...) }

	registry := c.id()
	req(1, 1, registry)
	sync := c.id()
	req(1, 0, sync)

	versions := map[string]uint32{
		"wl_compositor": 4, "wl_shm": 1, "zwlr_layer_shell_v1": 1,
		"wp_viewporter": 1, "wp_color_manager_v1": 1,
	}
	bound := map[string]uint32{}
	var target, desc, surface, layerSurface, viewport, buffer, colour uint32
	var size [2]int
	ready, synced := false, 0

	draw := func() {
		if !ready || size[0] == 0 {
			return
		}
		// Crop to fill, in case the image and output shapes differ.
		sw, sh := float64(fr.w), float64(fr.h)
		if k := float64(size[0]) / float64(size[1]); sw/sh > k {
			sw = sh * k
		} else {
			sh = sw / k
		}
		fixed := func(v float64) int { return int(v * 256) }
		req(viewport, 1, fixed((float64(fr.w)-sw)/2), fixed((float64(fr.h)-sh)/2), fixed(sw), fixed(sh))
		req(viewport, 2, size[0], size[1])
		req(colour, 1, desc, uint32(intentPerceptual))
		req(surface, 1, buffer, 0, 0)
		req(surface, 9, 0, 0, fr.w, fr.h)
		req(surface, 6)
	}

	for {
		obj, op, b, err := c.recv()
		if err != nil {
			return err
		}
		switch {
		case obj == registry && op == 0: // global
			name, iface := le.Uint32(b), str(b[4:])
			if v, ok := versions[iface]; ok {
				bound[iface] = c.id()
				req(registry, 0, name, iface, v, bound[iface])
			} else if iface == "wl_output" {
				id := c.id()
				req(registry, 0, name, iface, uint32(4), id)
				bound[fmt.Sprint("output ", id)] = id
			}

		case bound[fmt.Sprint("output ", obj)] != 0 && op == 4: // wl_output.name
			if str(b) == output {
				target = obj
			}

		case obj == sync && synced == 0: // globals known; wait for output names
			synced = 1
			for iface := range versions {
				if bound[iface] == 0 {
					return fmt.Errorf("compositor lacks %s", iface)
				}
			}
			sync = c.id()
			req(1, 0, sync)

		case obj == sync && synced == 1:
			synced = 2
			if target == 0 {
				return errGone
			}

			surface = c.id()
			req(bound["wl_compositor"], 0, surface)
			region := c.id()
			req(bound["wl_compositor"], 1, region)
			req(surface, 5, region) // empty input region

			viewport = c.id()
			req(bound["wp_viewporter"], 1, viewport, surface)

			pool := c.id()
			c.send(int(fr.f.Fd()), bound["wl_shm"], 0, pool, fr.w*fr.h*4)
			buffer = c.id()
			req(pool, 0, buffer, 0, fr.w, fr.h, fr.w*4, uint32(xrgb2101010))

			colour = c.id()
			req(bound["wp_color_manager_v1"], 2, colour, surface)
			params := c.id()
			req(bound["wp_color_manager_v1"], 5, params)
			req(params, 1, uint32(tfPQ))
			req(params, 3, uint32(primariesBT2020))
			// The real peak, so Hyprland doesn't tone-map down from 10,000 nits.
			req(params, 7, uint32(0), fr.maxNits)
			req(params, 8, fr.maxNits)
			desc = c.id()
			req(params, 0, desc)

			layerSurface = c.id()
			req(bound["zwlr_layer_shell_v1"], 0, layerSurface, surface, target, layer, "hdr-wallpaper")
			req(layerSurface, 1, uint32(15)) // anchor to all edges
			req(layerSurface, 2, -1)         // ignore the bar's exclusive zone
			req(surface, 6)

		case obj == desc && desc != 0:
			if op == 0 {
				return fmt.Errorf("image description rejected: %s", str(b[4:]))
			}
			ready = true
			draw()

		case obj == layerSurface && layerSurface != 0:
			if op == 1 { // closed
				return errGone
			}
			req(layerSurface, 6, le.Uint32(b)) // ack_configure
			size = [2]int{int(le.Uint32(b[4:])), int(le.Uint32(b[8:]))}
			draw()
		}
	}
}
