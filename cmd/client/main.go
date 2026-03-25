package main

import (
	"fmt"
	"log"
	"os"

	pb "github.com/david/grpc-filetransfer/gen/transfer"
	"github.com/david/grpc-filetransfer/internal/client"
	"github.com/david/grpc-filetransfer/internal/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	addr := "localhost:" + config.DefaultPort
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	c := pb.NewFileTransferClient(conn)

	switch os.Args[1] {
	case "upload":
		if len(os.Args) < 3 {
			fmt.Println("usage: client upload <filepath>")
			os.Exit(1)
		}
		if err := client.Upload(c, os.Args[2]); err != nil {
			log.Fatalf("upload failed: %v", err)
		}

	case "download":
		if len(os.Args) < 3 {
			fmt.Println("usage: client download <filename> [dest]")
			os.Exit(1)
		}
		name := os.Args[2]
		dest := name
		if len(os.Args) >= 4 {
			dest = os.Args[3]
		}
		if err := client.Download(c, name, dest); err != nil {
			log.Fatalf("download failed: %v", err)
		}

	case "list":
		if err := client.ListFiles(c); err != nil {
			log.Fatalf("list failed: %v", err)
		}

	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("usage: client <command> [args]")
	fmt.Println()
	fmt.Println("commands:")
	fmt.Println("  upload   <filepath>          upload a file")
	fmt.Println("  download <filename> [dest]   download a file")
	fmt.Println("  list                         list uploaded files")
}
