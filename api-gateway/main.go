package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	pb "github.com/Fahad-I-Khan/grpc-microservices/proto"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var grpcClient pb.UserServiceClient

func main() {
	// conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	grpcAddr := "localhost:50051"

	if val := os.Getenv("GRPC_SERVER"); val != "" {
		grpcAddr = val
	}

	var conn *grpc.ClientConn
	var err error

	for i := 0; i < 5; i++ {
		conn, err = grpc.DialContext(
			context.Background(),
			grpcAddr,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err == nil {
			break
		}
		log.Println("Retrying connection to gRPC server...")
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("Failed to connect to gRPC server:", err)
	}

	defer conn.Close()

	grpcClient = pb.NewUserServiceClient(conn)

	r := gin.Default()

	r.POST("/users", createUser)
	r.GET("/users/:id", getUser)
	r.GET("/users", listUsers)
	r.DELETE("/users/:id", deleteUser)

	log.Println("API Gateway running on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to run API Gateway:", err)
	}

}

func createUser(c *gin.Context) {
	var req struct {
		Name  string `json:"name" binding:"required"`
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	res, err := grpcClient.CreateUser(ctx, &pb.CreateUserRequest{
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, res)

}

func getUser(c *gin.Context) {
	id := c.Param("id")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	res, err := grpcClient.GetUser(ctx, &pb.GetUserRequest{
		Id: id,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, res)
}

func listUsers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	res, err := grpcClient.ListUsers(ctx, &pb.Empty{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{
		"res": res,
		"no":  len(res.Users),
	})
}

func deleteUser(c *gin.Context) {
	id := c.Param("id")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, err := grpcClient.DeleteUser(ctx, &pb.DeleteUserRequest{
		Id: id,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}
