package dugum

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"runtime"
	"vektordeposu/vektor"
)

const vektorKaydi = 8 + vektor.Bayt

// Yazıcı iki dosyaya aynı sırayla ekler. Yalnızca tamamlanmış çiftleri yayımla.
// Ofset, metin başlığının ilk baytıdır. Kurtarma mmap'ten önce çalışır.
func kurtar(m, v *os.File) (map[uint64]int64, error) {
	ms, err := m.Stat()
	if err != nil {
		return nil, err
	}
	vs, err := v.Stat()
	if err != nil {
		return nil, err
	}
	ofset := make(map[uint64]int64)
	var a, b int64
	var baslik [16]byte
	var vid [8]byte
	var veri [4096]byte // protokoldeki azami metin uzunluğu
	le := binary.LittleEndian
	for a < ms.Size() {
		if ms.Size()-a < 16 {
			break
		}
		if _, err = m.ReadAt(baslik[:], a); err != nil {
			return nil, err
		}
		id := le.Uint64(baslik[:])
		n := int64(le.Uint32(baslik[8:]))
		son := a + 16 + n
		if n == 0 || n > int64(len(veri)) || son > ms.Size() {
			if vs.Size()-b >= 2*vektorKaydi {
				return nil, fmt.Errorf("ara kayıt uzunluğu bozuk: %d", a)
			}
			break
		}
		if _, err = m.ReadAt(veri[:n], a+16); err != nil {
			return nil, err
		}
		if crc32.ChecksumIEEE(veri[:n]) != le.Uint32(baslik[12:]) {
			if son != ms.Size() {
				return nil, fmt.Errorf("ara kayıtta CRC hatası: %d", a)
			}
			break
		}
		if vs.Size()-b < vektorKaydi {
			break
		}
		if _, err = v.ReadAt(vid[:], b); err != nil {
			return nil, err
		}
		if _, varMi := ofset[id]; varMi || le.Uint64(vid[:]) != id {
			if son != ms.Size() || vs.Size()-b >= 2*vektorKaydi {
				return nil, fmt.Errorf("ara kayıtta id uyuşmazlığı: %d", a)
			}
			break
		}
		ofset[id] = a
		a = son
		b += vektorKaydi
	}
	// Önce vektörü kes. Arada çökülürse yine metin fazlası kalır.
	if b != vs.Size() {
		if err = kes(v, b); err != nil {
			return nil, err
		}
	}
	if a != ms.Size() {
		if err = kes(m, a); err != nil {
			return nil, err
		}
	}
	return ofset, nil
}

func kes(f *os.File, n int64) error {
	// Windows O_APPEND tanıtıcısında boyut değişikliğine izin vermiyor.
	var err error
	if runtime.GOOS == "windows" {
		err = os.Truncate(f.Name(), n)
	} else {
		err = f.Truncate(n)
	}
	if err != nil {
		return err
	}
	return f.Sync()
}
