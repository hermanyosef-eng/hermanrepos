// Package integration menguji kelima service sebagai proses sungguhan lewat api-gateway, dengan PostgreSQL
// dan RabbitMQ dari docker compose. Semua test memakai build tag "integration":
//
//	docker compose up -d postgres rabbitmq
//	go test -tags=integration ./...
//
// Data dev aman: database lockinspace_test dan vhost RabbitMQ lockinspace_test dibuat ulang di setiap run,
// dan email ditangkap server SMTP di dalam test. Kredensial dibaca dari .env di root proyek.
package integration
