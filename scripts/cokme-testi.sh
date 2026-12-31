#!/usr/bin/env bash
# Her senaryo ayrı bir Compose projesinde ve boş birimlerle başlar.
set -euo pipefail
cd "$(dirname "$0")/.."
export EMBEDDER=sahte-embedder DEPO=disk URETICI=''
tmp=$(mktemp -d)
echo "Test çıktıları: $tmp"
cat >"$tmp/test.yml" <<'YAML'
services:
  koordinator:
    environment:
      KOPYA: "2"
      YERLESIM: shard
    ports: !override
      - "127.0.0.1::7000"
YAML

dc() { docker compose -p "$proje" -f docker-compose.yml -f "$tmp/test.yml" "$@"; }
baglan() { exec 3<>"/dev/tcp/127.0.0.1/$port"; }
gonder() { printf '%s\n' "$1" >&3; }
oku() { IFS= read -r -t 15 cevap <&3; }

durum() {
    gonder STATS || return 1
    canli=0 toplam=0 kayit=0 dengeli=1
    while oku; do
        read -r tip id adres hal adet <<<"$cevap"
        case "$tip" in
            DUGUM)
                if [[ $hal == CANLI ]]; then
                    canli=$((canli+1))
                    kayit=$((kayit+adet))
                    if (( adet < 3200 || adet > 4800 )); then dengeli=0; fi
                fi ;;
            TOPLAM) toplam=$id; return 0 ;;
            *) return 1 ;;
        esac
    done
    return 1
}

bekle() {
    for ((j=0;j<60;j++)); do
        if baglan 2>/dev/null && durum && (( canli == $1 && toplam == $2 && kayit >= $3 )); then return; fi
        sleep 1
    done
    echo "Küme beklenen duruma gelmedi" >&2
    return 1
}

ekle() {
    gonder "ADD $1 deneme metni $1"
    oku
    [[ $cevap == OK ]] || { echo "ADD $1: $cevap" >&2; return 1; }
    echo "$1" >>"$liste"
}

dogrula() {
    while read -r i; do
        gonder "GET $i"
        oku
        [[ $cevap == "TEXT deneme metni $i" ]] || { echo "GET $i: $cevap" >&2; return 1; }
    done <"$liste"
}

sor() {
    local -A goruldu
    local id skor metin
    for ((q=1;q<=$1;q++)); do
        gonder "ASK 10 deneme metni $q"
        oku
        [[ $cevap == "RESULTS 10 $2/$2" ]]
        goruldu=()
        for ((h=0;h<10;h++)); do
            oku
            read -r id skor metin <<<"$cevap"
            [[ $id =~ ^[1-9][0-9]*$ && $skor =~ ^-?[0-9]+[.][0-9]+$ ]]
            [[ $metin == "deneme metni $id" && ! ${goruldu[$id]+var} ]]
            (( id <= $3 ))
            goruldu[$id]=1
            echo "$cevap"
        done
    done
}

senaryo() {
    proje="uye3-$BASHPID-$RANDOM"
    liste="$tmp/$1-ok.txt"
    export DUGUM_SAYISI=5
    if [[ $1 == M3 ]]; then DUGUM_SAYISI=2; fi
    trap 'dc down -v >&2' EXIT
    dc up -d --build koordinator dugum
    port=$(dc port koordinator 7000)
    port=${port##*:}
    bekle "$DUGUM_SAYISI" 0 0
    mapfile -t dugumler < <(dc ps -q dugum)
    hedef=${dugumler[RANDOM % DUGUM_SAYISI]}
    case "$1" in
        T2)
            for ((i=1;i<=10000;i++)); do ekle "$i"; done
            bekle 5 10000 20000
            (( dengeli && kayit == 20000 ))
            sor 20 5 10000 >"$tmp/once"
            docker kill -s KILL "$hedef"
            bekle 4 10000 0
            dogrula
            sor 20 4 10000 >"$tmp/sonra"
            diff -u "$tmp/once" "$tmp/sonra" ;;
        T3)
            for ((i=1;i<=100;i++)); do ekle "$i"; done
            bekle 5 100 200
            # Ana süreç ADD göndermeye devam ederken rastgele düğümü öldür.
            for ((i=101;i<=1000;i++)); do
                gonder "ADD $i deneme metni $i"
                if (( i == 101 )); then
                    docker kill -s KILL "$hedef" &
                    pid=$!
                fi
                oku
                case "$cevap" in
                    OK) echo "$i" >>"$liste" ;;
                    "ERROR YETERSIZ_KOPYA") ;;
                    *) echo "$cevap" >&2; return 1 ;;
                esac
            done
            # Docker komutu yük bittikten sonra tamamlanırsa çökme anı doğrulanamaz.
            if kill -0 "$pid" 2>/dev/null; then
                wait "$pid"
                echo "Yük bitmeden SIGKILL doğrulanamadı" >&2
                return 1
            fi
            wait "$pid"
            n=$(wc -l <"$liste")
            bekle 4 "$n" 0
            docker start "$hedef"
            bekle 5 "$n" "$((2*n))"
            dogrula ;;
        T4)
            for ((i=1;i<=5000;i++)); do ekle "$i"; done
            k=$(dc ps -q koordinator)
            docker kill -s KILL "$k"
            docker start "$k"
            bekle 5 5000 10000
            dogrula
            ekle 5001
            gonder "GET 5001"; oku
            [[ $cevap == "TEXT deneme metni 5001" ]] ;;
        M3)
            # İki düğüm ve R=2 ile her Kaydet izlenen düğüme de gider.
            docker exec "$hedef" sh -c 'strace -f -c -o /tmp/m3 -p "$(pidof dugum)"' &
            pid=$!
            sleep 1
            docker exec "$hedef" pidof strace
            for ((i=1;i<=1000;i++)); do ekle "$i"; done
            sor 100 2 1000 >"$tmp/ask"
            docker exec "$hedef" sh -c 'kill -INT "$(pidof strace)"'
            wait "$pid" || true
            docker exec "$hedef" cat /tmp/m3 | tee "$tmp/m3.txt"
            grep -q fsync "$tmp/m3.txt"
            bekle 2 1000 2000
            (( kayit == 2000 )) ;;
    esac
}

if (( $# == 0 )); then set -- T2 T3; fi
sonuc=0
for test in "$@"; do
    case "$test" in T2|T3|T4|M3) ;; *) exit 2 ;; esac
    set +e
    ( set -e; senaryo "$test" )
    kod=$?
    set -e
    if (( kod == 0 )); then echo "$test GECTI"; else echo "$test KALDI"; sonuc=1; fi
done
exit "$sonuc"
