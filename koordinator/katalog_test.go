package koordinator

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func onay() (Konum, error) { return Konum{7, []uint32{3, 5}}, nil }
func acTest(t *testing.T, dir string) *ShardYerlesim {
	t.Helper()
	y, e := YeniShardYerlesim(nil, 2, dir)
	if e != nil {
		t.Fatal(e)
	}
	return y
}
func TestEszamanli(t *testing.T) {
	y := acTest(t, t.TempDir())
	defer y.Kapat()
	sonuc := make(chan error, 32)
	for range 32 {
		go func() { sonuc <- y.katalog.yaz(1, 2, onay) }()
	}
	n := 0
	for range 32 {
		if e := <-sonuc; e == nil {
			n++
		} else if e != ErrVar {
			t.Fatal(e)
		}
	}
	if n != 1 || y.Toplam() != 1 {
		t.Fatal(n)
	}
	if e := y.katalog.yaz(2, 2, func() (Konum, error) { return Konum{7, []uint32{3, 3}}, nil }); e != ErrYetersizKopya {
		t.Fatal(e)
	}
	if _, ok := y.konum(2); ok {
		t.Fatal("eksik kopya görünür")
	}
	if e := y.katalog.yaz(2, 2, onay); e != nil {
		t.Fatal(e)
	}
}
func TestKatalogCokme(t *testing.T) {
	if dir := os.Getenv("UYE3_TEST_DIZINI"); dir != "" {
		y := acTest(t, dir)
		if e := y.katalog.yaz(42, 2, onay); e != nil {
			t.Fatal(e)
		}
		if _, e := y.katalog.f.WriteString("yarım"); e != nil {
			t.Fatal(e)
		}
		fmt.Println("hazır")
		time.Sleep(time.Minute)
		return
	}
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestKatalogCokme$")
	c.Env = append(os.Environ(), "UYE3_TEST_DIZINI="+dir)
	out, e := c.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	if e = c.Start(); e != nil {
		t.Fatal(e)
	}
	sc := bufio.NewScanner(out)
	if !sc.Scan() || sc.Text() != "hazır" {
		t.Fatal(sc.Text())
	}
	if e = c.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	if c.Wait() == nil {
		t.Fatal("beklenmeyen normal kapanış")
	}
	y := acTest(t, dir)
	yer, ok := y.konum(42)
	if !ok || yer.Shard != 7 || yer.Dugumler[1] != 5 || y.katalog.shard[7][0] != 3 || y.Toplam() != 1 {
		t.Fatal(yer)
	}
	if e = y.katalog.yaz(43, 2, onay); e != nil {
		t.Fatal(e)
	}
	if e = y.Kapat(); e != nil {
		t.Fatal(e)
	}
	y = acTest(t, dir)
	defer y.Kapat()
	if y.Toplam() != 2 {
		t.Fatal(y.Toplam())
	}
}
func TestKatalogBozuk(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "katalog.log")
	if e := os.WriteFile(p, []byte("00000000 {}\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := YeniShardYerlesim(nil, 2, dir); e == nil {
		t.Fatal("bozuk kayıt kabul edildi")
	}
}
func TestKatalogYazmaHatasi(t *testing.T) {
	y := acTest(t, t.TempDir())
	// Açık görünen katalogda gerçek dosya yazma hatası oluştur.
	if e := y.katalog.f.Close(); e != nil {
		t.Fatal(e)
	}
	if e := y.katalog.yaz(1, 2, onay); e == nil || y.Toplam() != 0 {
		t.Fatal("hatalı yazma onaylandı")
	}
}

func TestKatalogHataSonrasi(t *testing.T) {
	y := acTest(t, t.TempDir())
	if err := y.katalog.f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := y.katalog.yaz(8, 2, onay); err == nil {
		t.Fatal("disk hatası bekleniyordu")
	}
	err := y.katalog.yaz(9, 2, func() (Konum, error) {
		t.Fatal("disk hatasına rağmen dağıtım başladı")
		return onay()
	})
	if err == nil || y.Toplam() != 0 {
		t.Fatal("hatalı yazım görünür oldu")
	}
}

func TestBekleyenKayit(t *testing.T) {
	y := acTest(t, t.TempDir())
	defer y.Kapat()
	basladi := make(chan struct{})
	devam := make(chan struct{})
	sonuc := make(chan error, 1)
	go func() {
		sonuc <- y.katalog.yaz(1, 2, func() (Konum, error) {
			close(basladi)
			<-devam
			return Konum{}, ErrYetersizKopya
		})
	}()
	<-basladi
	_, gorunur := y.konum(1)
	ayni := y.katalog.yaz(1, 2, onay)
	farkli := y.katalog.yaz(2, 2, onay)
	close(devam)
	if err := <-sonuc; err != ErrYetersizKopya || gorunur || ayni != ErrVar || farkli != nil || y.Toplam() != 1 {
		t.Fatal(err, gorunur, ayni, farkli, y.Toplam())
	}
	if err := y.katalog.yaz(1, 2, onay); err != nil {
		t.Fatal(err)
	}
}

func TestKopyaDegisimi(t *testing.T) {
	dir := t.TempDir()
	y := acTest(t, dir)
	if err := y.katalog.yaz(1, 2, onay); err != nil {
		t.Fatal(err)
	}
	if err := y.katalog.yaz(2, 2, func() (Konum, error) { return Konum{7, []uint32{0, 5}}, nil }); err != ErrYetersizKopya {
		t.Fatal(err)
	}
	if err := y.katalog.yaz(2, 2, func() (Konum, error) { return Konum{7, []uint32{4, 5}}, nil }); err != nil {
		t.Fatal(err)
	}
	if err := y.Kapat(); err != nil {
		t.Fatal(err)
	}
	if _, err := YeniShardYerlesim(nil, 1, dir); err == nil {
		t.Fatal("farklı R kabul edildi")
	}
	y = acTest(t, dir)
	defer y.Kapat()
	eski, _ := y.konum(1)
	eski.Dugumler[0] = 99
	tekrar, _ := y.konum(1)
	if tekrar.Dugumler[0] != 3 || y.katalog.shard[7][0] != 4 {
		t.Fatal(tekrar, y.katalog.shard)
	}
}
