package koordinator

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// Düğümler, gerçekten Kaydet onayı veren kopyalardır.
type Konum struct {
	Shard    uint32
	Dugumler []uint32
}
type satir struct {
	ID uint64
	Konum
}

type katalog struct {
	mu       sync.RWMutex
	f        *os.File
	kayit    map[uint64]Konum
	shard    map[uint32][]uint32
	bekleyen map[uint64]bool
	hata     error
}

func (k *katalog) ekle(s satir) {
	k.kayit[s.ID] = s.Konum
	k.shard[s.Shard] = s.Dugumler
}

func gecerli(ids []uint32, r int) bool {
	if len(ids) != r {
		return false
	}
	goruldu := make(map[uint32]bool)
	for _, id := range ids {
		if id == 0 || goruldu[id] {
			return false
		}
		goruldu[id] = true
	}
	return true
}

func katalogAc(dir string, r int) (*katalog, error) {
	if r < 1 {
		return nil, ErrYetersizKopya
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "katalog.log"), os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	k := &katalog{f: f, kayit: make(map[uint64]Konum), shard: make(map[uint32][]uint32), bekleyen: make(map[uint64]bool)}
	if err = k.yukle(r); err != nil {
		f.Close()
		return nil, err
	}
	return k, nil
}

func (k *katalog) yukle(r int) error {
	okuyucu := bufio.NewReader(k.f)
	var son int64
	for {
		b, err := okuyucu.ReadBytes('\n')
		if err == io.EOF {
			if len(b) == 0 {
				return nil
			}
			// Satır sonu gelmediyse yazma tamamlanmamıştır.
			if err = k.f.Truncate(son); err != nil {
				return err
			}
			return k.f.Sync()
		}
		if err != nil {
			return err
		}
		var s satir
		if len(b) < 10 || string(b[:9]) != fmt.Sprintf("%08x ", crc32.ChecksumIEEE(b[9:len(b)-1])) ||
			json.Unmarshal(b[9:], &s) != nil || !gecerli(s.Dugumler, r) {
			return fmt.Errorf("katalog bozuk veya KOPYA değişmiş, ofset %d", son)
		}
		if _, ok := k.kayit[s.ID]; ok {
			return fmt.Errorf("katalogda çift id %d", s.ID)
		}
		k.ekle(s)
		son += int64(len(b))
	}
}

// Aynı id için tek yazıcı. Farklı id'lerin ağ çağrıları kilit dışında çalışır.
func (k *katalog) yaz(id uint64, r int, dagit func() (Konum, error)) error {
	k.mu.Lock()
	if _, ok := k.kayit[id]; ok || k.bekleyen[id] {
		k.mu.Unlock()
		return ErrVar
	}
	// Disk hatasından sonra düğümlerde yeni sahipsiz kayıt oluşturma.
	if k.hata != nil {
		err := k.hata
		k.mu.Unlock()
		return err
	}
	k.bekleyen[id] = true
	k.mu.Unlock()

	yer, err := dagit()
	k.mu.Lock()
	defer k.mu.Unlock()
	defer delete(k.bekleyen, id)
	if err != nil {
		return err
	}
	if !gecerli(yer.Dugumler, r) {
		return ErrYetersizKopya
	}
	if k.hata != nil {
		return k.hata
	}
	yer.Dugumler = append([]uint32(nil), yer.Dugumler...)
	s := satir{id, yer}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(k.f, "%08x %s\n", crc32.ChecksumIEEE(b), b)
	if err == nil {
		err = k.f.Sync()
	}
	if err != nil {
		// Belirsiz kuyruğun arkasına yeni onay ekleme.
		k.hata = errors.Join(errors.New("katalog yeniden açılmalı"), err)
		return k.hata
	}
	k.ekle(s)
	return nil
}

// Getir ve Sor yalnızca onaylanmış kayıtları görebilir.
func (y *ShardYerlesim) konum(id uint64) (Konum, bool) {
	k := y.katalog
	k.mu.RLock()
	defer k.mu.RUnlock()
	yer, ok := k.kayit[id]
	yer.Dugumler = append([]uint32(nil), yer.Dugumler...)
	return yer, ok
}

func (y *ShardYerlesim) Kapat() error {
	k := y.katalog
	k.mu.Lock()
	defer k.mu.Unlock()
	k.hata = os.ErrClosed
	return k.f.Close()
}
