# Система предзаказа напитков и блюд в кофейне


## Запуск через Docker 

docker compose --progress plain build
docker compose up -d
docker compose ps




Веб морда http://localhost:8080 
Свагер меню http://localhost:8081/docs/ 
Свагер заказов http://localhost:8082/docs/ 
Кафка вебка http://localhost:8083
Редис вебка http://localhost:5540
Постгря localhost:15432
грпс меню localhost:9090
грпс ордеров(заказов)localhost:9091


## Чек логов докера
docker compose logs -f menu orders
docker compose down (-v сохраняет данные вроде как)




## Генерация прото и моков 
docker build --target generated --output type=local,dest=. -f menu/Dockerfile .
docker build --target generated --output type=local,dest=. -f orders/Dockerfile .

## Тесты
cd menu
go test -coverprofile=coverage.out ./internal/services/menuService
go tool cover -func=coverage.out
cd ../orders
go test -coverprofile=coverage.out ./internal/services/ordersService
go tool cover -func=coverage.out

либо чере мейки(make cov)
