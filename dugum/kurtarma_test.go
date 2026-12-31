package dugum

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

func TestKurtarma(t *testing.T) {
	le := binary.LittleEndian
	kayit := func(id uint64) []byte {
		p := []byte("çığ")
		b := le.AppendUint64(nil, id)
		b = le.AppendUint32(b, uint32(len(p)))
		return append(le.AppendUint32(b, crc32.ChecksumIEEE(p)), p...)
	}
	v := func(id uint64) []byte { b := make([]byte, vektorKaydi); le.PutUint64(b, id); return b }
	bozuk := kayit(2)
	bozuk[16] ^= 1
	uzun := kayit(2)
	le.PutUint32(uzun[8:], ^uint32(0))
	for _, tc := range []struct {
		ad   string
		m, v []byte
		hata bool
	}{
		{"uzunluk", uzun, v(2), false},
		{"ara_uzunluk", append(uzun, kayit(3)...), append(v(2), v(3)...), true},
		{"ara_id", append(kayit(2), kayit(3)...), append(v(4), v(3)...), true},
		{"çift_id", kayit(1), v(1), false},
		{"temiz", nil, nil, false},
		{"başlık", kayit(2)[:9], nil, false},
		{"yarım", kayit(2)[:17], nil, false},
		{"CRC", bozuk, v(2), false},
		{"vektör_yarım", kayit(2), v(2)[:30], false},
		{"yalnız_metin", kayit(2), nil, false},
		{"yalnız_vektör", nil, v(2), false},
		{"id", kayit(2), v(3), false},
		{"orta", append(bozuk, kayit(3)...), append(v(2), v(3)...), true},
	} {
		t.Run(tc.ad, func(t *testing.T) {
			dir := t.TempDir()
			once := [][]byte{append(kayit(1), tc.m...), append(v(1), tc.v...)}
			yollar := []string{filepath.Join(dir, "metin.dat"), filepath.Join(dir, "vektor.dat")}
			for i, p := range yollar {
				if err := os.WriteFile(p, once[i], 0600); err != nil {
					t.Fatal(err)
				}
			}
			for range 2 {
				d, err := AcDiskDepo(dir)
				if (err != nil) != tc.hata {
					t.Fatal(err)
				}
				if err == nil {
					o, ok := d.ofset[1]
					if !ok || o != 0 || d.Sayi() != 1 {
						t.Fatal(d.ofset)
					}
					if err = d.Kapat(); err != nil {
						t.Fatal(err)
					}
				}
				for i, p := range yollar {
					bekle := [][]byte{kayit(1), v(1)}[i]
					if tc.hata {
						bekle = once[i]
					}
					b, err := os.ReadFile(p)
					if err != nil || !bytes.Equal(b, bekle) {
						t.Fatal(p, err, len(b))
					}
				}
			}
		})
	}
}

func TestOfsetler(t *testing.T) {
	dir := t.TempDir()
	le := binary.LittleEndian
	var metin, vektor []byte
	for _, p := range []string{"a", "Türkçe", string(bytes.Repeat([]byte("x"), 4096))} {
		id := uint64(len(p))
		metin = le.AppendUint64(metin, id)
		metin = le.AppendUint32(metin, uint32(len(p)))
		metin = le.AppendUint32(metin, crc32.ChecksumIEEE([]byte(p)))
		metin = append(metin, p...)
		vektor = le.AppendUint64(vektor, id)
		vektor = append(vektor, make([]byte, vektorKaydi-8)...)
	}
	for ad, b := range map[string][]byte{"metin.dat": metin, "vektor.dat": vektor} {
		if e := os.WriteFile(filepath.Join(dir, ad), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	d, e := AcDiskDepo(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Kapat()
	if d.Sayi() != 3 || d.ofset[8] != 17 || d.ofset[4096] != 41 {
		t.Fatal(d.ofset)
	}
}
