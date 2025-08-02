package main

import (
	"context"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	pb "grpc-helloworldclient/grpc-hello-world/proto"
)

const (
	grpcAddress = "127.0.0.1:50051"
)

func main() {
	app := fiber.New()

	// สร้าง gRPC connection ไว้นอก handler เพื่อ reuse
	conn, err := grpc.NewClient(grpcAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to gRPC server: %v", err)
	}
	defer conn.Close()
	greeterClient := pb.NewGreeterClient(conn)

	// สร้าง endpoint บน HTTP
	app.Get("/hello/:name", func(c *fiber.Ctx) error {
		name := c.Params("name")

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		// เรียก gRPC
		resp, err := greeterClient.SayHello(ctx, &pb.HelloRequest{Name: name})
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument:
					return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
						"error":   "Invalid input",
						"message": st.Message(),
					})
				}
			}
		}

		// ตอบกลับเป็น JSON
		return c.JSON(fiber.Map{
			"message": resp.GetMessage(),
		})
	})

	log.Fatal(app.Listen(":8080"))
}
