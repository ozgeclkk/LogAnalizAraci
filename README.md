Log Analiz Aracı 

Bu proje, sistem loglarını hem statik dosya analizi hem de gerçek zamanlı izleme yöntemiyle inceleyen, siber güvenlik ihlallerini tespit eden bir analiz aracıdır. Uygulama tamamen Dockerize edilmiş olup, taşınabilir ve ölçeklenebilir bir yapıdadır.

Proje İsterleri ve Çözümler

Uygulama, belirtilen tüm teknik gereksinimleri karşılamaktadır:

    Dosya Bazlı Analiz: /var/log/auth.log, /var/log/syslog ve nginx/access.log gibi kritik logları tarar ve özetler oluşturur.

    Gerçek Zamanlı İzleme: Yeni eklenen log satırlarını anlık olarak okuyup, kural eşleşmesi durumunda anında uyarı üretir.

    Kural Tabanlı Tespit: Esnek YAML konfigürasyonu sayesinde failed password, error, ssh gibi anahtar kelimeler üzerinden tehdit tespiti yapar.

    Raporlama: Tespit edilen tüm olayları Excel uyumlu CSV formatında rapor dosyası olarak kaydeder.

    Menü Yapısı: Terminal üzerinden yönetilebilen, neon renk paletli interaktif bir kullanıcı menüsü sunar.

Docker ile Çalıştırma

Proje Dockerize edilmiştir, bu sayede sisteminizde Go kurulu olmasa bile aşağıdaki adımlarla çalıştırabilirsiniz:
1. İmajı Oluşturma

Terminali proje dizininde açın ve şu komutu çalıştırın:
Bash

docker build -t log-analizcisi .

2. Projeyi Çalıştırma

Komut Satırı (CLI) Modu İçin:
Sistem loglarını (örneğin: /var/log/auth.log) Docker konteyneri içinden okuyabilmek için host dizinini volume olarak bağlamanız gerekir:
Bash

docker run -it --rm -v /var/log:/var/log log-analizcisi

 Kullanım ve Menü Yapısı

Uygulama başlatıldığında sizi modern, neon mor ve pembe temalı bir menü karşılar:

    Log Dosyası Analiz Et: Belirlediğiniz bir log dosyasını baştan sona tarar ve özet çıkartır.

    Gerçek Zamanlı Log İzleme: Belirtilen log dosyasını "canlı" olarak takip eder ve her yeni olayda uyarı verir.

    Aktif Kuralları Listele: rules.yaml dosyasından yüklenen güncel tespit kurallarını gösterir.

    Güvenli Çıkış: Uygulamayı sonlandırır.

    Raporlama Örneği

Analiz bittikten sonra "CSV raporu üretilsin mi?" sorusuna "y" cevabı verdiğinizde, reports/ klasörü altında tarih etiketli bir dosya oluşturulur:

    Format: analiz_raporu_20260131_1500.csv

    İçerik: Kritiklik Seviyesi, Kural Adı, Kaynak IP, Zaman ve Orijinal Mesaj.