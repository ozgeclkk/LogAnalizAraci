package parser

import (
	"regexp"
	"strings"
)

type LogGirisi struct {
	Zaman string
	IP    string
	Mesaj string
}

func SatirParcala(satir string) LogGirisi {

	ipRegex := regexp.MustCompile(`(\d{1,3}\.){3}\d{1,3}`)
	ip := ipRegex.FindString(satir)
	if ip == "" {
		ip = "Bilinmiyor"
	}

	parcalar := strings.Fields(satir)
	zamanDamgasi := ""
	if len(parcalar) >= 3 {
		zamanDamgasi = strings.Join(parcalar[:3], " ")
	}

	return LogGirisi{
		Zaman: zamanDamgasi,
		IP:    ip,
		Mesaj: satir,
	}
}
