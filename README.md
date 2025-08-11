# TCP Load Balancer

Go dilinde yazılmış basit bir TCP load balancer. Gelen bağlantıları Round Robin algoritması ile backend sunuculara dağıtır.

## Özellikler

- TCP bağlantılarını backend sunuculara yönlendirir
- Round Robin algoritması ile istekleri sırayla dağıtır
- Eşzamanlı bağlantıları güvenli şekilde yönetir
- İstemci ve sunucu arasında şeffaf veri aktarımı

## Çalıştırma

```bash
go run main.go
```

Load balancer `localhost:8080` adresinde çalışmaya başlar.

## Test

Önce backend sunucularınızı çalıştırın (port 5001, 5002, 5003), sonra:

```bash
telnet localhost 8080
```

## Yapılandırma

```go
listenAddr = "localhost:8080"    // Load balancer adresi
server = []string{               // Backend sunucular
    "localhost:5001",
    "localhost:5002", 
    "localhost:5003",
}
```

## Diğer Load Balancing Algoritmaları

- **Weighted Round Robin**: Sunuculara ağırlık değerleri atanır
- **Least Connections**: En az aktif bağlantısı olan sunucuya yönlendirir
- **IP Hash**: İstemci IP'sine göre belirli sunucuya yönlendirir
- **Random**: Rastgele backend seçimi
- **Health Check**: Sadece sağlıklı sunuculara trafik gönderir
