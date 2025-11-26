package handler

import (
	"context"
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

type JsonAuth struct {
	UserId      int64  `json:"sub" binding:"required"`
	AccessToken string `json:"tkn" binding:"required"`
}

type JsonRefresh struct {
	DeviceId     string `json:"dId" binding:"required"`
	RefreshToken string `json:"rTkn" binding:"required"`
	Proof        string `json:"proof" binding:"required"`
}

const URL = "localhost:50051"

// Start запускает Handler requests (обработчик запросов)
func Start() {
	//	Cозадем gin-роутер со стандартным промежуточным состоянием (логер и восстановление)
	router := gin.Default()

	router.POST("/login", loginHandler)

	router.POST("/auth/access", authAccessHandler)

	router.POST("/auth/refresh", authRefreshHandler)

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	router.Run()
}

// loginHandler обрабатывает вызов post /login
func loginHandler(c *gin.Context) {

	//Создаем подключение к grpc серверу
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

	//Опеределяем map для проверки строк переданных значений
	strsForContainsAny := make(map[string]string)
	strsForContainsAny["email"] = json.Email
	strsForContainsAny["password"] = json.Password

	if err := utils.ContainsAny(&strsForContainsAny, " ", "\t", "\n"); err != nil {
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

func authAccessHandler(c *gin.Context) {
	//Создаем подключение к grpc серверу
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
	var json JsonAuth
	if err := c.ShouldBindJSON(&json); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		log.Println(err)
		return
	}

	//Опеределяем map для проверки строк переданных значений
	strsForContainsAny := make(map[string]string)
	strsForContainsAny["token"] = json.AccessToken

	if err := utils.ContainsAny(&strsForContainsAny, " ", "\t", "\n"); err != nil {
		log.Println(err)
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": err},
		)
		return
	}

	//Получаем результат аутентификации
	data, err := client.Auth(ctx, &pb.AuthRequest{ATkn: json.AccessToken})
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

// Обаботчик запроса на обновление access токена
func authRefreshHandler(c *gin.Context) {
	//Создаем подключение к grpc серверу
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
	var json JsonRefresh
	if err := c.ShouldBindJSON(&json); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		log.Println(err)
		return
	}

	//Опеределяем map для проверки строк переданных значений
	strsForContainsAny := make(map[string]string)
	strsForContainsAny["token"] = json.RefreshToken

	if err := utils.ContainsAny(&strsForContainsAny, " ", "\t", "\n"); err != nil {
		log.Println(err)
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": err},
		)
		return
	}

	//Получаем результат аутентификации
	userAgent := c.GetHeader("User-Agent")
	data, err := client.Refresh(ctx, &pb.RotateRefreshRequest{DId: json.DeviceId, RTkn: json.RefreshToken, Proof: json.Proof, UAg: userAgent})
	log.Println(err)
	if err != nil {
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
