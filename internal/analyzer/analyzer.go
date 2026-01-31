package analyzer

import (
	"LogAnalizAraci/internal/config"
	"LogAnalizAraci/internal/parser"
	"strings"
)

type Sonuc struct {
	KuralAdi     string
	KritikSeviye string
	Giris        parser.LogGirisi
}

func Eslesme(giris parser.LogGirisi, kurallar []config.Kural) (Sonuc, bool) {
	for _, kural := range kurallar {
		if strings.Contains(giris.Mesaj, kural.Kalıp) {
			return Sonuc{
				KuralAdi:     kural.Ad,
				KritikSeviye: kural.KritikSeviye,
				Giris:        giris,
			}, true
		}
	}
	return Sonuc{}, false
}
