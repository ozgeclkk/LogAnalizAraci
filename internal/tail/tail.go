package tail

import (
	"LogAnalizAraci/internal/alert"
	"LogAnalizAraci/internal/analyzer"
	"LogAnalizAraci/internal/config"
	"LogAnalizAraci/internal/parser"
	"fmt"

	"github.com/hpcloud/tail"
)

func LogTakip(dosyaYolu string, kurallar []config.Kural) {
	t, hata := tail.TailFile(dosyaYolu, tail.Config{
		Follow:    true,
		ReOpen:    true,
		MustExist: true,
	})

	if hata != nil {
		fmt.Printf("Hata:Dosya izlenemiyor %s: %v\n", dosyaYolu, hata)
		return
	}

	fmt.Printf("\n\033[32m[+] %s dosyası canlı olarak izleniyor...\033[0m\n", dosyaYolu)
	fmt.Println("Durdurmak için CTRL+C tuş kombinasyonunu kullanabilirsiniz.")

	for satir := range t.Lines {
		giris := parser.SatirParcala(satir.Text)
		if sonuc, bulundu := analyzer.Eslesme(giris, kurallar); bulundu {
			alert.Notify(sonuc)
		}
	}
}
