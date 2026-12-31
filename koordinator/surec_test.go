//go:build linux && entegrasyon

package koordinator

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vektordeposu/vektor"
)

// İzole test ortamında gerçek süreçleri çalıştır. Test verileri ADD yerine
// doğrudan hazırlanır. Bu yüzden bu sınama T3 veya T4 yerine geçmez.
func TestSurecKurtarma(t *testing.T) {
	dir := t.TempDir()
	kd := filepath.Join(dir, "k")
	dd := filepath.Join(dir, "d")
	y := acTest(t, kd)
	for id := uint64(1); id <= 5000; id++ {
		if e := y.katalog.yaz(id, 2, onay); e != nil {
			t.Fatal(e)
		}
	}
	if e := y.Kapat(); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(dd, 0700); e != nil {
		t.Fatal(e)
	}
	p := []byte("örnek")
	le := binary.LittleEndian
	m := le.AppendUint64(nil, 1)
	m = le.AppendUint32(m, uint32(len(p)))
	m = le.AppendUint32(m, crc32.ChecksumIEEE(p))
	m = append(m, p...)
	v := le.AppendUint64(nil, 1)
	v = append(v, make([]byte, vektor.Bayt)...)
	dosyalar := map[string][]byte{
		filepath.Join(dd, "metin.dat"):  m,
		filepath.Join(dd, "vektor.dat"): v,
	}
	for yol, b := range dosyalar {
		if e := os.WriteFile(yol, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	log := filepath.Join(kd, "katalog.log")
	ilk, e := os.ReadFile(log)
	if e != nil {
		t.Fatal(e)
	}
	dosyalar[log] = ilk

	// Test betiği ayrı ağ ad alanında çalışır.
	t.Setenv("VERI", kd)
	t.Setenv("YERLESIM", "shard")
	t.Setenv("KOPYA", "2")
	t.Setenv("EMBEDDER", "sahte-embedder")
	t.Setenv("URETICI", "")
	for tur := 1; tur <= 2; tur++ {
		k := baslat(t, "koordinator", "-istemci", "127.0.0.1:17000", "-kume", "127.0.0.1:17001")
		d := baslat(t, "dugum", "-ad", "dugum-3", "-depo", "disk", "-veri", dd, "-koordinator", "127.0.0.1:17001", "-dinle", "127.0.0.1:17103", "-ilan", "127.0.0.1:17103")
		hazirBekle(t)
		if tur == 1 {
			// Tam kayıtların sonuna yarım başlık ekleyip açık süreçleri öldür.
			for yol := range dosyalar {
				f, e := os.OpenFile(yol, os.O_APPEND|os.O_WRONLY, 0)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = f.WriteString("yarim"); e != nil {
					t.Fatal(e)
				}
				if e = f.Close(); e != nil {
					t.Fatal(e)
				}
			}
		} else {
			for yol, b := range dosyalar {
				got, e := os.ReadFile(yol)
				if e != nil || !bytes.Equal(got, b) {
					t.Fatalf("%s: kurtarılan baytlar farklı, hata %v", yol, e)
				}
			}
		}
		for _, c := range []*exec.Cmd{d, k} {
			if e := c.Process.Kill(); e != nil {
				t.Fatal(e)
			}
			if c.Wait() == nil {
				t.Fatal("SIGKILL bekleniyordu")
			}
		}
	}
	y = acTest(t, kd)
	defer y.Kapat()
	for id := uint64(1); id <= 5000; id++ {
		yer, ok := y.konum(id)
		if !ok || yer.Shard != 7 || len(yer.Dugumler) != 2 || yer.Dugumler[0] != 3 || yer.Dugumler[1] != 5 {
			t.Fatal(id, yer)
		}
	}
	if e := y.katalog.yaz(5001, 2, onay); e != nil {
		t.Fatal(e)
	}
}

func baslat(t *testing.T, ad string, args ...string) *exec.Cmd {
	t.Helper()
	c := exec.Command(ad, args...)
	c.Stderr = os.Stderr
	if e := c.Start(); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if c.ProcessState == nil {
			c.Process.Kill()
			c.Wait()
		}
	})
	return c
}

func hazirBekle(t *testing.T) {
	t.Helper()
	son := time.Now().Add(30 * time.Second)
	for time.Now().Before(son) {
		c, e := net.DialTimeout("tcp", "127.0.0.1:17000", time.Second)
		if e == nil {
			c.SetDeadline(time.Now().Add(2 * time.Second))
			fmt.Fprintln(c, "STATS")
			s := bufio.NewScanner(c)
			canli := false
			for s.Scan() {
				if s.Text() == "DUGUM 3 127.0.0.1:17103 CANLI 1" {
					canli = true
				}
				if strings.HasPrefix(s.Text(), "TOPLAM ") {
					if canli && s.Text() == "TOPLAM 5000" {
						c.Close()
						return
					}
					break
				}
			}
			c.Close()
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("STATS beklenen düğüm ve katalog sayılarını bildirmedi")
}
