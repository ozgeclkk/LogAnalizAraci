package main

import (
	"LogAnalizAraci/internal/analyzer"
	"LogAnalizAraci/internal/config"
	"LogAnalizAraci/internal/menu"
	"LogAnalizAraci/internal/parser"
	"LogAnalizAraci/internal/report"
	"LogAnalizAraci/internal/tail"
	"bufio"
	"fmt"
	"os"
)

func main() {
	cfg, hata := config.KurallariYukle("rules/rules.yaml")
	if hata != nil {
		fmt.Printf("Kritik Hata: Kurallar yuklenemedi: %v\n", hata)
		return
	}

	for {
		menu.PrintHeader()

		var secim string
		fmt.Scanln(&secim)

		switch secim {
		case "1":
			fmt.Println("\n Analiz edilecek dosya yolu: ")
			var dosyaYolu string
			fmt.Scanln(&dosyaYolu)

			dosya, hata := os.Open(dosyaYolu)
			if hata != nil {
				fmt.Println("\033[31m[X] Hata: Dosya açılamadı! Lütfen yolu kontrol edin.\033[0m")
				continue
			}

			var bulunanSonuclar []analyzer.Sonuc
			tarayici := bufio.NewScanner(dosya)

			fmt.Println("\n[*] Analiz işlemi başlatıldı...")

			for tarayici.Scan() {
				giris := parser.SatirParcala(tarayici.Text())
				if sonuc, bulundu := analyzer.Eslesme(giris, cfg.Kurallar); bulundu {
					bulunanSonuclar = append(bulunanSonuclar, sonuc)
				}
			}
			dosya.Close()

			fmt.Printf("\n İşlem Tamamlandı. %d olay tespit edildi.\n", len(bulunanSonuclar))

			if len(bulunanSonuclar) > 0 {
				fmt.Println("\n┌──────────┬──────────────────────┬─────────────────┬────────────────────┐")
				fmt.Println("│ SEVİYE   │ KURAL ADI            │ KAYNAK IP       │ ZAMAN              │")
				fmt.Println("├──────────┼──────────────────────┼─────────────────┼────────────────────┤")

				for _, s := range bulunanSonuclar {
					fmt.Printf("│ %-8s │ %-20s │ %-15s │ %-18s │\n",
						s.KritikSeviye, s.KuralAdi, s.Giris.IP, s.Giris.Zaman)
				}
				fmt.Println("└──────────┴──────────────────────┴─────────────────┴────────────────────┘")

				fmt.Print("\n CSV raporu üretilsin mi? (y/n): ")
				var kayitSecimi string
				fmt.Scanln(&kayitSecimi)
				if kayitSecimi == "y" || kayitSecimi == "Y" {
					fmt.Println("[INFO] CSV raporu üretiliyor...")
					raporAdi, hata := report.Kaydet(bulunanSonuclar)
					if hata != nil {
						fmt.Printf("[X] Rapor hatası: %v\n", hata)
					} else {
						fmt.Printf("[+] Rapor başarıyla oluşturuldu: %s\n", raporAdi)
					}
				}
			}

		case "2":
			fmt.Print("Takip edilecek dosya yolu: ")
			var dosyaYolu string
			fmt.Scanln(&dosyaYolu)
			tail.LogTakip(dosyaYolu, cfg.Kurallar)

		case "3":
			fmt.Println("\n\033[35m [SİSTEMDE YÜKLÜ AKTİF KURALLAR]\033[0m")
			fmt.Println("    --------------------------------------------------")
			if len(cfg.Kurallar) == 0 {
				fmt.Println("    [!] Yüklü kural bulunamadı.")
			}
			for _, kural := range cfg.Kurallar {
				fmt.Printf("    • [%-8s] %-20s (Kalıp: %s)\n",
					kural.KritikSeviye, kural.Ad, kural.Kalıp)
			}
			fmt.Println("    --------------------------------------------------")
			fmt.Print("\n    Devam etmek için Enter'a basın...")
			fmt.Scanln()

		case "4":
			fmt.Println("Sistemden çıkılıyor...")
			os.Exit(4)

		default:
			fmt.Println("Geçersiz seçim, tekrar deneyin.")
		}
	}
}
