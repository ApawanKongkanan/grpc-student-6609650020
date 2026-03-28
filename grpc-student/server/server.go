package main

import (
	"context"
	"log"
	"net"

	pb "grpc-student/studentpb"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedStudentServiceServer
}

// ✔ ของเดิม
func (s *server) GetStudent(ctx context.Context, req *pb.StudentRequest) (*pb.StudentResponse, error) {
	return &pb.StudentResponse{
		Id:    req.Id,
		Name:  "Apawan",
		Major: "Computer Science",
		Email: "apawan@example.com",
	}, nil
}

// 🔥 เติมตรงนี้
func (s *server) ListStudents(ctx context.Context, req *pb.Empty) (*pb.StudentListResponse, error) {
	return &pb.StudentListResponse{
		Student: []*pb.StudentResponse{
			{
				Id:    1,
				Name:  "Apawan",
				Major: "Computer Science",
				Email: "apawan@example.com",
				Phone: "0812345678",
			},
			{
				Id:    2,
				Name:  "Somchai",
				Major: "IT",
				Email: "somchai@example.com",
				Phone: "0899999999",
			},
		},
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	s := grpc.NewServer()
	pb.RegisterStudentServiceServer(s, &server{})

	log.Println("Server running on port 50051...")
	s.Serve(lis)
}
