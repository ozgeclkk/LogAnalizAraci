package alert

import (
	"LogAnalizAraci/internal/analyzer"
	"fmt"
	"strings"
)

func Notify(sonuc analyzer.Sonuc) {
	kirmizi := "\033[31m"
	sari := "\033[33m"
	sifirla := "\033[0m"

	renk := sifirla
	seviye := strings.ToLower(sonuc.KritikSeviye)

	if seviye == "critical" || seviye == "high" {
		renk = kirmizi
	} else {
		renk = sari
	}

	fmt.Printf("\n%sGÜVENLİK İHLALİ TESPİT EDİLDİ %s\n", renk, sifirla)
	fmt.Printf("   ┝  Önem Derecesi : %s%s%s\n", renk, sonuc.KritikSeviye, sifirla)
	fmt.Printf("   ┝  Kural Adı     : %s\n", sonuc.KuralAdi)
	fmt.Printf("   ┝  Kaynak IP     : %s\n", sonuc.Giris.IP)
	fmt.Printf("   ┕  Ham Log       : %s\n", sonuc.Giris.Mesaj)
	fmt.Println(strings.Repeat("-", 60))
}
