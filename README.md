[ TableLink Code Test - 29 November 2025 ]

Language : Go


Framework : Fiber


Database : PostgreSQL (Running from Docker)


#How To Run

1. Generate Proto first "buf generate" 
2. Dont Forget to create .env 
3. And run " go run app/main.go " or "./run.sh"


Here env: 


```env
DB_HOST=127.0.0.1
DB_USER=dev
DB_PASSWORD=dev
DB_NAME=table_link
DB_PORT=54320
DB_TIMEZONE=Asia/Jakarta
PORT=3500

```