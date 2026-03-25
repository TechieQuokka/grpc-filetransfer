package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "github.com/david/grpc-filetransfer/gen/transfer"
	"github.com/david/grpc-filetransfer/internal/config"
	"github.com/david/grpc-filetransfer/internal/server"
	"google.golang.org/grpc"
)

func main() {
	port := flag.String("port", config.DefaultPort, "server port")
	dir := flag.String("dir", config.DefaultDir, "upload directory")
	flag.Parse()

	if err := os.MkdirAll(*dir, 0o755); err != nil {
		log.Fatalf("failed to create upload dir: %v", err)
	}

	lis, err := net.Listen("tcp", ":"+*port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	srv := grpc.NewServer()
	pb.RegisterFileTransferServer(srv, server.New(*dir))

	// Graceful shutdown.
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		fmt.Println("\nshutting down...")
		srv.GracefulStop()
	}()

	fmt.Printf("server listening on :%s (dir: %s)\n", *port, *dir)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
