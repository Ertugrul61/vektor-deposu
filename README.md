# Dağıtık Vektör Deposu — Şablon

Sistem Programlama 2026–2027 dönem ödevinin şablon reposudur. Ödevin bütün
ayrıntıları (mimari, görevler, testler, puanlama, takvim) ödev metninde
anlatılmaktadır. Bu dosyada yalnızca şablonun nasıl çalıştırıldığı yer almaktadır.

### 📄 [Ödev metni için tıklayınız](odev/ODEV-METNI.md)

- [Ödevin akışı: bir cümle sisteme nasıl girer, bir soru nasıl cevaplanır?](odev/ODEV-AKISI.md)
- [Uygulama: ödevdeki sistem çağrılarının C ve Go örnekleri](uygulama/README.md)

Şablon ilk günden uçtan uca çalışmaktadır: küme kurulmakta, masallar yüklenmekte,
sorular anlamca aranmakta ve dil modeli cevap üretmektedir. Ancak kayıtlar yalnızca
bellekte ve tek kopya tutulmaktadır; bir düğüm `kill -9` ile öldürüldüğünde kayıtlar
kaybolmaktadır. Bu eksikleri gidermek sizin görevinizdir.

## Üye 3 · Kalıcılık, kurtarma ve test

[İş bölümü ve değerlendirme](odev/ODEV-METNI.md#102-iş-bölümü) kapsamında
@burakdemir-dev düğüm kurtarmasını, kalıcı kataloğu ve çökme senaryolarını hazırladı.
Şablonun varsayılan bellek ve basit yerleşim ayarları değişmedi.

### Düğümün açılması

`AcDiskDepo` iki dosyayı açıp eşlemeden önce `kurtar` çağırır.
Üye 1'in yazıcısı aynı kilit altında önce metni, ardından vektörü eklemeli
ve her dosyayı ayrı ayrı `Sync` etmelidir. Bu sıra sayesinde iki dosyanın
ortak, sağlam başlangıcı korunabilir.

1. 16 baytlık metin başlığını oku. Uzunluğu protokoldeki 4096 bayt sınırıyla
   ve kalan dosya boyuyla karşılaştır. IEEE CRC32 yalnızca metnin baytlarını kapsar.
2. Aynı sıradaki 1544 baytlık vektör kaydının tam olduğunu ve aynı kimliği
   taşıdığını doğrula. Haritaya metin başlığının başlangıç ofsetini ekle.
3. Son geçerli çiftin ötesini önce vektörden, sonra metinden kes ve diske yaz.
   Linux'ta `File.Truncate` açık dosya üzerinde `ftruncate` kullanır.
   İki kesme arasında çökülürse bir sonraki açılış fazla metni yine temizler.
   Ortada saptanan CRC hatasında açılış durur. Okuma hatası bozulma sayılmaz.

Örneğin ikinci metin tamamlanıp ikinci vektörün 30 baytı yazıldığında
süreç ölürse ilk çift kalır. İkinci kimlik yeniden yazılabilir.
Biçimde vektör verisinin CRC'si yoktur. Boy ve kimlik değişmeden oluşan
vektör bit hataları bu yöntemle saptanamaz.

### Koordinatörün açılması ve eşzamanlı ADD

`katalog.log` satırı sekiz onaltılık CRC32 hanesi, boşluk, JSON ve satır
sonundan oluşur. CRC yalnızca JSON baytları içindir. JSON alanları
`ID`, `Shard` ve gerçekten onay veren `Dugumler` listesidir.
Açılışta her kimliğin kendi kopyaları ve her shard'ın son bilinen listesi
yüklenir. Satır sonu eksik kuyruk kesilir. Tam satırda CRC hatası, yinelenen
kimlik veya farklı KOPYA ayarı varsa dosya korunur ve açılış hata verir.

`katalog.yaz` kimliği kilit altında ayırır. İkinci istek `ErrVar` alır.
Ağ çağrıları sırasında kilit serbesttir. R farklı onaydan sonra satır ekleme
ve `Sync` aynı kilit altında yapılır. Başarılı olursa bellek güncellenir.
Disk hatasında yeni onaylar yeniden açılışa kadar durur. Onay gönderilmeden
hemen önce süreç ölürse geçerli satır yeniden yüklenebilir.

Üye 2, `Ekle` içindeki dağıtım fonksiyonundan gerçek `Konum` değerini döndürmeli,
`Getir` ve `Sor` içinde `y.konum(id)` ile katalog dışı sonuçları elemelidir.
Üye 1, `Kaydet`, `Getir`, `Ara`, mmap ve çalışma zamanı kilitlerini bağlamalıdır.
Bu iki bağlantı tamamlanmadan uçtan uca disk ve shard modu hazır değildir.

### Testler ve ölçüm

Linux ortamında depo kökünden çalıştırın. Betik Bash, Docker Compose
(`!override` destekli), `diff` ve `grep` kullanır. Her senaryo geçici bir proje
açar, yalnızca o projenin birimlerini kaldırır. OK listeleri ve ölçüm çıktısı
başta yazdırılan geçici dizinde kalır.

```bash
go build ./...
go test -v ./dugum ./koordinator
bash scripts/cokme-testi.sh          # T2 ve T3
bash scripts/cokme-testi.sh T4 M3
```

1 Ocak 2027, tek bilgisayar. Linux amd64 hedefinde Go derlemesi,
iki Docker imajının derlenmesi, Compose yapılandırması ve Bash sözdizimi
denetimi geçti. Linux üzerinde `go test -race -count=1 -timeout 120s ./...`
birim testlerinde veri yarışı bildirmedi. Süreç testi ayrı çalıştırıldı.
Aşağıdaki bağımsız sınama için Go, Bash ve Linux
konteynerleri çalıştırabilen Docker yeterlidir. Projenin mevcut veri
dizinlerine erişmez. İlk çalıştırmada derleme ve 5.000 ayrı `fsync` zaman alabilir.

```bash
bash scripts/kurtarma-testi.sh
```

| Bağımsız sınama | Sonuç | Denetim |
|---|---|---|
| Düğüm | PASS · 14 vaka | Bozuk CRC, yarım başlık ve vektör, uzunluk sınırı, kimlik, ortadaki hatada dosyaları koruma, çok baytlı metin ofsetleri |
| Katalog | PASS · 7 test | 32 eşzamanlı istekte tek başarı, bekleyen kaydın gizlenmesi, başka kimlikle ilerleme, hata sonrası yeniden deneme, bozuk satır, yazma hatası ve kopya değişimi |
| Gerçek süreçlerle kurtarma | PASS · 1 test | Koordinatör ve düğümün SIGKILL sonrası açılması, STATS, dosyaların birebir doğrulanması ve yeni katalog kaydı |

`TestSurecKurtarma` bir düğümde tek metin-vektör çifti ve katalogda 5.000
girdi hazırlar. Kopya onaylarını test fonksiyonu sağlar. İzole Docker ağında
gerçek koordinatör, sahte embedder ve düğüm başlatılır. Üç dosyanın sonuna
beşer bayt eklenir. Düğüm ve koordinatör öldürülüp aynı dizinlerle başlatılır.
STATS tekrar bir canlı düğümde bir kayıt ve katalogda 5.000 girdi göstermelidir.
Dosyaların ilk hâliyle aynı olduğu ve 5.000 kimliğin konumları doğrulanır.
Ardından katalog API'siyle 5.001'inci girdi eklenir. Bu sınama ağ üzerinden
5.000 ADD ve GET çalıştırmadığı için T4 ayrı değerlendirilir.

**Sistem çağrısı gözlemi.** Linux üzerinde `strace -f -qq -y -e trace=ftruncate,fsync`
ile CRC ve katalog çökme testlerinde şu işlemler gözlendi. Tüm çağrılar 0 döndü.

| Test | Gözlenen işlem | Gerekçe |
|---|---|---|
| CRC | Önce vektör 1544, sonra metin 22 bayta kesildi. Her kesmeden sonra bir fsync geldi. | Sağlam çiftin vektörü 8 + 1536 bayt, metni 16 bayt başlık ve 6 bayt UTF-8 veridir. |
| Katalog çökmesi | İlk yazmada fsync, yeniden açılışta 46 bayta ftruncate ve fsync, sonraki yazmada fsync | İlk geçerli satır korunurken yarım son satır atıldı. |

Bu iz yalnızca kurtarma çağrılarını gösterir. M3 yük ölçümü aşağıdaki küme testlerine dahildir.

| Senaryo | Denetim | Durum |
|---|---|---|
| T2 | 5 düğüm, R=2, 10.000 ADD, düğüm başına 3200–4800 kayıt. Bir düğüm öldükten sonra 10.000 metin ve 20 sabit ASK 10 karşılaştırması | BLOCKED |
| T3 | ADD sürerken rastgele düğümü öldür, yeniden başlat, bütün OK kimliklerini GET ile denetle | BLOCKED |
| T4 | 5.000 ADD sonrası koordinatörü öldür, yeniden başlat, tümünü oku ve 5001'i ekleyip oku | BLOCKED |
| M3 | İki düğüm ve R=2 ile bir düğümde 1.000 Kaydet ve 100 Ara sırasında `strace -f -c` | BLOCKED |

Bu sonuçlar eksik entegrasyondan kaynaklanıyor. M3 için gerçek çağrı sayısı
henüz ölçülmedi. Yazma sırasına göre her yeni kayıt için iki dosya
senkronizasyonu beklenir. Koordinatörün katalog senkronizasyonu düğüm izinde
yer almaz. T2 için betik çökme öncesi sonuçları referans alır.
T6 ayrıca en az dört fiziksel makine gerektirir.


## Repo nasıl kullanılmalıdır?

- Bu repo, grubun **yalnızca bir üyesi** tarafından fork'lanmalıdır (sağ üstteki
  **Fork** düğmesi). Diğer üyeler bu fork'a collaborator olarak eklenmeli
  (Settings → Collaborators) ve bütün grup aynı fork üzerinde çalışmalıdır.
- Biten ödev, fork'un `main` dalına **push** edilmeli ya da dallardan pull request
  açılarak fork'un içinde **merge** edilmelidir. Şablon repoya
  (`Omu-Ceng-Research/vektor-deposu`) pull request açılmamalıdır.
- Teslim, fork'un `main` dalına konan `v1.0` etiketiyle, en geç **3 Ocak 2027 Pazar 23.59**
  yapılmaktadır (ayrıntılar: [ödev metni, 11.1](odev/ODEV-METNI.md#111-teslim)).
- 3 ve 4 kişilik gruplar için önerilen iş bölümü ve haftalık plan
  [ödev metninin 10. bölümünde](odev/ODEV-METNI.md#10-çalışma-takvimi-ve-iş-bölümü) verilmektedir.

```bash
git clone https://github.com/<fork-sahibi>/vektor-deposu
cd vektor-deposu
# ... çalışma ...
git push origin main
git tag v1.0 && git push origin v1.0      # teslim
```

## İçindekiler

| Bileşen | Dosya | Durum |
|---|---|---|
| Küme üyeliği: katılım, kalp atışı, CANLI/OLU | `koordinator/kume.go`, `dugum/uyelik.go` | hazır |
| gRPC arayüzü ve üretilmiş kodu | `proto/kume.proto`, `kumepb/` | hazır |
| Düğümler arası mesaj (Selam) | `dugum/sunucu.go`, `dugum/uyelik.go` | hazır |
| İstemci protokolü (ADD, GET, ASK, ANSWER, STATS, QUIT) | `koordinator/protokol.go`, `koordinator/sunucu.go` | hazır |
| Embedding modeli (çocuk process, pipe) | `koordinator/embedder.go`, `cmd/sahte-embedder` | hazır |
| Dil modeli ile cevap üretme | `koordinator/uretici.go` | hazır |
| Tek komutla çalıştırma | `docker-compose.yml`, `Dockerfile`, `.env` | hazır |
| Ölçüm ve test araçları (`yuk`, `onbellek`, `strace-dugum.sh`) | `cmd/yuk`, `cmd/onbellek`, `scripts/strace-dugum.sh` | hazır |
| **Görev A:** sistem çağrılarıyla diske yazma | `dugum/disk.go` | **★ sizin** |
| **Görev B:** shard koordinasyonu, katalog | `koordinator/yerlesim.go` | **★ sizin** |
| Çökme testi scripti | `scripts/cokme-testi.sh` | **★ sizin** |
| Geçici yerine-koyucular | `dugum/bellek.go`, `koordinator/basit_yerlesim.go` | hazır, sonra kullanılmayacak |

## 1. Gereksinimler

- Docker Desktop (Windows, macOS) ya da Docker Engine (Linux)
- `go-baslangic` reposundaki ortam. İmajlar ilk çalıştırmada kendiliğinden
  indirilmektedir (toplam ~2,5 GB, bir kez).
- Docker Desktop'ta en az 4 GB bellek ayrılmış olmalıdır (Settings → Resources).

## 2. Tek komutla çalıştırma

Repo klasöründe:

```bash
docker compose up --build
```

1 koordinatör (gerçek embedding modeliyle), 5 depolama düğümü ve dil modeli
başlamaktadır. Düğümler kendiliğinden kümeye katılmakta ve birbirlerine selam
göndermektedir. Durdurmak için Ctrl+C'ye basınız.

Arka planda çalıştırmak ve günlükleri izlemek için:

```bash
docker compose up --build -d
docker compose logs -f koordinator
docker compose logs -f dugum
```

## 3. Masalınızı yükleme ve soru sorma

Grubunuza verilen `grup-NN.txt` dosyasını `veri/` klasörüne kopyalayınız. Sonra:

```bash
docker compose exec koordinator bash /kod/scripts/yukle.sh /kod/veri/grup-NN.txt
docker compose exec koordinator bash /kod/scripts/sor.sh "ASK 3 Kahramanın atının adı neydi?"
docker compose exec koordinator bash /kod/scripts/sor.sh "ANSWER 5 Kahramanın atının adı neydi?"
docker compose exec koordinator bash /kod/scripts/sor.sh STATS
```

Masalınız gelene kadar `veri/ornek-masal.txt` dosyası kullanılabilir; örnek
sorular ve beklenen cevaplar `veri/ornek-sorular.txt` dosyasındadır.
Bütün soruları tek seferde sormak ve beklenen cevabın bulunup bulunmadığını görmek için:

```bash
docker compose exec koordinator yuk soru-testi /kod/veri/ornek-sorular.txt          # yalnızca ASK
docker compose exec koordinator yuk soru-testi -answer /kod/veri/ornek-sorular.txt  # ANSWER da (yavaş)
```

Hazır `BellekDepo` ile 25 sorunun 21'inde doğru cümle ilk 5 sonuç içinde gelmektedir. Kendi
kodunuzla da aynı sonuç alınmalıdır. Kendi masalınız için aynı biçimde (`soru<TAB>beklenen`)
bir soru dosyası yazabilirsiniz.

Komutları elle yazmak için koordinatöre bağlanınız:

```bash
docker compose exec koordinator nc localhost 7000
```

Embedding modelinin metinleri nasıl sayılara çevirdiğini kümeden bağımsız görmek için:

```bash
docker compose exec koordinator vektorle /kod/veri/ornek-masal.txt
docker compose exec koordinator vektorle -sor "Değerli eşyayı kim çaldı?" /kod/veri/ornek-masal.txt
```

## 4. Kümeyle oynama

| Amaç | Komut |
|---|---|
| Düğüm sayısını 8 yapmak | `docker compose up -d --scale dugum=8` |
| 3. düğümü `kill -9` ile öldürmek | `docker kill -s KILL vektor-deposu-dugum-3` |
| 3. düğümü yeniden başlatmak | `docker start vektor-deposu-dugum-3` |
| Koordinatörü öldürmek | `docker kill -s KILL vektor-deposu-koordinator-1` |
| Embedder'ı öldürmek | `docker compose exec koordinator pkill -9 -f model-embedder` |
| 3. düğümün sistem çağrılarını izlemek | `docker compose exec --index 3 dugum sh -c 'strace -f -p $(pidof dugum)'` |
| 3. düğümün veri klasörüne bakmak | `docker compose exec --index 3 dugum ls -l /veri/dugum-3` |
| Kümeyi durdurmak (veriler kalır) | `docker compose down` |
| Kümeyi verileriyle birlikte silmek | `docker compose down -v` |

### 4.1 Ölçüm araçları

Ölçümler (ödev metni, bölüm 8) için şu araçlar hazır verilmektedir. Yük ölçümlerinde
`.env` dosyasında `EMBEDDER=sahte-embedder` kullanınız; gerçek model cümle başına 30–100 ms
harcadığı için sizin kodunuzun süresini gölgelemektedir.

| Amaç | Komut | Ölçüm |
|---|---|---|
| 10.000 ADD gönderip saniyedeki ADD sayısını ve gecikmeyi ölçmek | `docker compose exec koordinator yuk ekle -n 10000 -es 8` | M2 |
| 100 ASK gönderip gecikme dağılımını ölçmek | `docker compose exec koordinator yuk sor -n 100 -k 10` | M1, M4 |
| Bir düğümün sistem çağrılarını bir komut süresince saymak | `bash scripts/strace-dugum.sh 1 yuk ekle -n 1000 -es 1` | M3 |
| Bir dosyanın yüzde kaçının sayfa önbelleğinde olduğunu görmek | `docker compose exec --index 1 dugum onbellek durum /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir dosyayı önbellekten atmak (soğuk önbellek; root gerekmez) | `docker compose exec --index 1 dugum onbellek bosalt /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir komutun süresini, CPU zamanını ve page fault sayılarını görmek | `/usr/bin/time -v <komut>` | M1, M5 |

- `yuk ekle` her seferinde aynı cümleleri üretmektedir (`-tohum`); id'ler `-ilk` ile verilmektedir. Aynı id ikinci kez gönderilirse `ERROR VAR` alınmaktadır.
- `yuk` bilgisayarınızdan da çalıştırılabilmektedir: `go run ./cmd/yuk -adres 127.0.0.1:7000 sor -n 100`.
- `onbellek bosalt`, `posix_fadvise(POSIX_FADV_DONTNEED)` ile yalnızca verilen dosyanın sayfalarını atmaktadır; `echo 3 > /proc/sys/vm/drop_caches` gibi bütün sistemi etkilememekte ve Docker Desktop'ta da çalışmaktadır. Ardından `onbellek durum` ile %0'a indiği doğrulanmalıdır.
- `strace-dugum.sh` çıktısı `strace-dugum-<no>.txt` dosyasına da yazılmaktadır. R=2 ve 5 düğümde her kayıt yalnızca 2 düğüme gittiği için seçilen düğüm isteklerin bir kısmını görmektedir.

## 5. Ayarlar

`.env` (docker compose kendiliğinden okumaktadır):

| Değişken | Değerler |
|---|---|
| `DUGUM_SAYISI` | düğüm sayısı (varsayılan 5) |
| `DEPO` | `bellek` (hazır) · `disk` (Görev A) |
| `EMBEDDER` | `model-embedder` (gerçek model) · `sahte-embedder` (testler, hızlı ve deterministik) |

`kume.conf` (koordinatör):

| Değişken | Değerler |
|---|---|
| `KOPYA` | her kaydın kaç düğümde saklanacağı, R (varsayılan 2) |
| `YERLESIM` | `basit` (hazır) · `shard` (Görev B) |

Ayar değiştirildikten sonra `docker compose up --build -d` komutunu tekrar çalıştırınız.

## 6. Geliştirme döngüsü

Kodu değiştirdikten sonra yalnızca şu komut yeterlidir; değişen imajlar yeniden
derlenmekte ve değişen konteynerler yeniden başlatılmaktadır:

```bash
docker compose up --build -d
```

Docker Compose olmadan, process'ler hâlinde (strace ve `kill -9` denemeleri için
en kolay yol) `go-baslangic` ortamının içinde:

```bash
bash scripts/yerel-kume.sh 3 disk        # 1 koordinatör + 3 düğüm, sahte-embedder ile
kill -9 $(cat veri/log/dugum-2.pid)
strace -f -e trace=write,fsync -p $(cat veri/log/dugum-1.pid)
bash scripts/yerel-kume.sh durdur
```

## 7. Grupta çok makineli çalıştırma

Gruplar 3–4 kişiden oluşmaktadır; sistem en az iki makinede çalıştırılmaktadır.
Makineler iki türe ayrılmaktadır:

| Makine | Sayı | Çalışan | Script |
|---|---|---|---|
| Dil modeli makinesi | 1 | llama.cpp sunucusu (port 8081) | `scripts/dil-modeli.sh` |
| Küme makineleri | en az 1 | koordinatör (yalnızca birinde, port 7000/7001) ve düğümler (port 7101–7109) | `scripts/kume-makinesi.sh` |

**Her grup dil modelini kendi bilgisayarlarından birinde çalıştırmaktadır;** bölüm
tarafından ortak bir dil modeli sunucusu verilmemektedir. Ekran kartı
gerekmemektedir: Qwen3.5-4B (`orta`) yalnızca işlemciyle de çalışmaktadır (dizüstü
bir işlemcide bir cevap yaklaşık 10–30 saniye). **Dil modeli makinesi olarak belleği
en fazla olan (en az 8 GB) bilgisayarı seçiniz.** Grupta NVIDIA ekran kartlı bir
bilgisayar varsa o seçilip 9B modeli (`buyuk --gpu`) kullanılabilmektedir. Grup
sayısına göre dağılım şöyledir:

| Grup | Dil modeli makinesi | Küme makineleri |
|---|---|---|
| 3 kişi | A | B: koordinatör ve düğümler; C: düğümler |
| 4 kişi | A | B: koordinatör ve düğümler; C ve D: düğümler |

Dil modeli makinesi de isterse düğüm çalıştırabilmektedir (düğümler az bellek
kullanmaktadır). Bütün makineler aynı ağda olmalı ve güvenlik duvarı ilgili
portlara izin vermelidir.

### 7.1 Dil modeli makinesi

```bash
bash scripts/dil-modeli.sh kucuk         # Qwen3.5-0.8B, indirme yok, ~1,5 GB RAM
bash scripts/dil-modeli.sh orta          # Qwen3.5-4B, ~3 GB bir kez indirilir, ~4 GB RAM (önerilen)
bash scripts/dil-modeli.sh buyuk --gpu   # Qwen3.5-9B, ~5,7 GB, NVIDIA ekran kartıyla
```

Script modeli indirmekte (SHA-256 ile doğrulamaktadır), sunucuyu başlatmakta,
bir deneme sorusu göndermekte ve koordinatör makinesinde çalıştırılacak komutu
basmaktadır. Sunucu arka planda çalışmaya devam etmektedir:

```bash
bash scripts/dil-modeli.sh dene          # bir soru gönderip süresini ölçer
docker logs -f vektor-dil-modeli         # günlükler
bash scripts/dil-modeli.sh durdur
```

### 7.2 Küme makineleri

Koordinatör makinesinde (dil modeli 10.0.0.7'de çalışıyorsa):

```bash
bash scripts/kume-makinesi.sh koordinator 10.0.0.7
```

Her düğüm **ayrı bir terminalde** başlatılmaktadır; koordinatör makinesi de
düğüm çalıştırabilmektedir. Koordinatörün IP'si 10.0.0.5 ise:

```bash
bash scripts/kume-makinesi.sh dugum 10.0.0.5 1     # 1. terminal
bash scripts/kume-makinesi.sh dugum 10.0.0.5 2     # 2. terminal
```

Düğümün adı makinenin IP'sinin son sayısından ve düğüm numarasından
oluşmaktadır: 10.0.0.12 makinesindeki 2. düğüm `dugum-122` adını almakta ve
7102 portunu dinlemektedir. Aynı komut tekrar çalıştırıldığında düğüm aynı
kimlikle ve aynı veri klasörüyle kümeye geri dönmektedir.

| Amaç | Komut |
|---|---|
| Düğümü `kill -9` ile öldürmek | `docker kill -s KILL dugum-122` |
| Düğümü düzgünce durdurmak | düğümün terminalinde Ctrl+C |
| Düğümün sistem çağrılarını izlemek | `docker exec dugum-122 sh -c 'strace -f -p $(pidof dugum)'` |
| Bu makinedeki kümeyi durdurmak | `bash scripts/kume-makinesi.sh durdur` |

Depo türü `.env` dosyasındaki `DEPO` değişkeninden alınmaktadır. IP
kendiliğinden bulunamazsa (Windows/WSL'de) `ipconfig` ile bakılan adres
verilmelidir:

```bash
IP=10.0.0.12 bash scripts/kume-makinesi.sh dugum 10.0.0.5 1
```

Tek başına geliştirme yaparken (dil modeli makinesine erişim yokken) koordinatör
`yok` ile başlatılabilmektedir; o durumda ANSWER dışındaki bütün komutlar
çalışmaktadır:

```bash
bash scripts/kume-makinesi.sh koordinator yok
```

## 8. gRPC kodunun yeniden üretilmesi

`proto/kume.proto` değiştirilirse `kumepb/` yeniden üretilmelidir. `protoc`,
`protoc-gen-go` ve `protoc-gen-go-grpc` kurulu bir ortamda:

```bash
protoc --go_out=. --go_opt=module=vektordeposu --go-grpc_out=. --go-grpc_opt=module=vektordeposu proto/kume.proto
```

Değişikliğin gerekçesi README'nize yazılmalıdır.
