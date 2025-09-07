# VueltitoBot
Este proyecto es un bot que permite llevar el control de gastos en el mes, facilitando el seguimiento de los 
gastos y obteniendo un resumen de los mismos para identificar donde tenemos mayores gastos-

## Requisitos
- Go >= 1.23.0
- Una cuenta en openAI y configurar un api key para interactuar con el api a partir de prompts
- Una base de datos mongo

## Variables de entorno
TELEGRAM_TOKEN=
OPENAI_API_KEY=
MONGO_URI=
TIMEOUT_MONGODB_CONNECTION=
TIMEOUT_CHAT=
TIMEOUT_CYCLES=
TIMEOUT_CACHE=

## Run
### Local
- go mod tidy
- go run .