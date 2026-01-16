module parser/processor-http

go 1.24.0

toolchain go1.24.11

require (
	github.com/PuerkitoBio/goquery v1.11.0
	github.com/joho/godotenv v1.5.1
	github.com/streadway/amqp v1.1.0
	parser/shared v0.0.0
)

require (
	github.com/andybalholm/cascadia v1.3.3 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/lib/pq v1.10.9 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.19 // indirect
	github.com/rs/zerolog v1.34.0 // indirect
	golang.org/x/net v0.47.0 // indirect
	golang.org/x/sys v0.38.0 // indirect
)

replace parser/shared => ../shared
