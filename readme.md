Prasyarat: 
1. Go (v1.21.3 atau terbaru)
2. PostgreSQL (v13 atau terbaru) atau Docker
3. SQLC (go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest)
4. Echo (go get github.com/labstack/echo/v4)
5. Driver PostgreSQL (go get github.com/lib/pq)
6. Vipert (opsional, untuk konfigurasi: go get github.com/spf13/viper)

How to running:
1. sqlc generate
2. oapi-codegen -package api -generate types,server,spec api/face-api.yaml > api/api.gen.go
3. go run cmd/server/main.go

Note: image recognition kurang sempurna


test:
curl --location 'http://localhost:8080/api/v1/register' \
--form 'name="John Doe"' \
--form 'email="johndoe@example.com"' \
--form 'face_image=@"/home/satria/Pictures/satria.jpg"'

curl --location 'http://localhost:8080/api/v1/attendance' \
--form 'location="Office"' \
--form 'face_image=@"/home/satria/Pictures/dua.jpeg"'


