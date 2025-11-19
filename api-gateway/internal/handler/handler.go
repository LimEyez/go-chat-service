package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	pb "github.com/limeyez/go-chat-service/api-gateway/api"
	"github.com/limeyez/go-chat-service/api-gateway/internal/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// JsonLogin показывает ожидаемые данные от юсера в формате json
type JsonLogin struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Start запускает Handler requests (обработчик запросов)
func Start() {
	//	Cозадем gin-роутер со стандартным промежуточным состоянием (логер и восстановление)
	router := gin.Default()

	router.POST("/login", loginHandler)

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	router.Run()
}

// loginHandler обрабатывает вызов post /login
func loginHandler(c *gin.Context) {

	const URL = "localhost:50051"

	client, ctx, conn, cancel, err := setupGrpcClient(c.Request.Context(), URL)
	if err != nil {
		log.Println(err)
		c.JSON(
			http.StatusBadGateway,
			gin.H{"error": "ошибка подключения к сервису входа"},
		)
		return
	}
	defer conn.Close()
	defer cancel()

	//Проверка на наличие правильного json на входе
	var json JsonLogin
	if err := c.ShouldBindJSON(&json); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		log.Println(err)
		return
	}

	if utils.ContainsAny(json.Email, " ", "\t", "\n") {
		err = errors.New("email содержит недопустимые символы")
		log.Println(err)
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": err},
		)
		return
	}

	if utils.ContainsAny(json.Password, " ", "\t", "\n") {
		err = errors.New("password содержит недопустимые символы")
		log.Println(err)
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": err},
		)
		return
	}

	//Получаем результат входа
	data, err := client.Login(ctx, &pb.LoginRequest{Eml: json.Email, Psd: json.Password})
	if err != nil {
		log.Println(err)
		c.JSON(
			http.StatusUnauthorized,
			gin.H{"error": err},
		)
		return
	}
	c.JSON(http.StatusOK, data)
}

// setupGrpcClient устанавливает соединение
func setupGrpcClient(parentCtx context.Context, url string) (client pb.SsoClient, ctx context.Context, conn *grpc.ClientConn, cancelCtx context.CancelFunc, err error) {
	conn, err = grpc.NewClient(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, nil, nil, err
	}
	client = pb.NewSsoClient(conn)
	// (WithTimeout позволяет отменить контекст по истечении таймаута)
	ctx, cancelCtx = context.WithTimeout(parentCtx, time.Second*5)
	return client, ctx, conn, cancelCtx, nil
}
