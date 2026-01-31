package report

import (
	"LogAnalizAraci/internal/analyzer"
	"encoding/csv"
	"fmt"
	"os"
	"time"
)

func Kaydet(sonuclar []analyzer.Sonuc) (string, error) {
	zaman := time.Now().Format("20060102_150405")
	dosyaYolu := fmt.Sprintf("reports/analiz_raporu_%s.csv", zaman)

	dosya, hata := os.Create(dosyaYolu)
	if hata != nil {
		return "", hata
	}
	defer dosya.Close()

	dosya.WriteString("\xEF\xBB\xBF")

	yazici := csv.NewWriter(dosya)
	yazici.Comma = ';'
	defer yazici.Flush()

	yazici.Write([]string{"--- GÜVENLİK ANALİZ RAPORU ---"})
	yazici.Write([]string{"Oluşturulma Tarihi:", time.Now().Format("02.01.2026 17:04")})
	yazici.Write([]string{"Toplam Tespit Edilen Olay:", fmt.Sprintf("%d", len(sonuclar))})
	yazici.Write([]string{""})

	yazici.Write([]string{"Kritiklik", "Kural Adı", "IP Adresi", "Zaman Damgası", "Log Mesajı"})

	for _, s := range sonuclar {
		yazici.Write([]string{
			s.KritikSeviye,
			s.KuralAdi,
			s.Giris.IP,
			s.Giris.Zaman,
			s.Giris.Mesaj,
		})
	}
	yazici.Write([]string{""})
	yazici.Write([]string{"------------------ RAPOR SONU  ------------------"})
	return dosyaYolu, nil
}
