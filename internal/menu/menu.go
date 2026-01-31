package menu

import (
	"fmt"
)

func PrintHeader() {
	mor := "\033[35m"
	pembe := "\033[38;5;205m"
	sifirla := "\033[0m"

	fmt.Println(mor + "\n          LOG ANALİZCİ MENÜ" + sifirla)
	fmt.Print(pembe)
	fmt.Println("    ┌───────┬───────────────────────────────┐")
	fmt.Println("    │       │ Menü                      │")
	fmt.Println("    ├───────┼───────────────────────────────┤")
	fmt.Print(sifirla)
	fmt.Printf("    │   %s1%s   │ Log dosyasını analiz et       │\n", mor, sifirla)
	fmt.Printf("    │   %s2%s   │ Gerçek zamanlı log izleme     │\n", mor, sifirla)
	fmt.Printf("    │   %s3%s   │ Aktif kuralları listele       │\n", mor, sifirla)
	fmt.Printf("    │   %s4%s   │ Sistemden güvenli çıkış       │\n", mor, sifirla)
	fmt.Print(pembe)
	fmt.Println("    └───────┴───────────────────────────────┘")
	fmt.Print(sifirla)
	fmt.Print(mor + "\n    Seçiminizi girin : " + sifirla)
}
