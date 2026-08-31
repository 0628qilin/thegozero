package main

import (
	"flag"
	"fmt"

	"thegozero/application/user/rpc/internal/config"
	"thegozero/application/user/rpc/internal/server"
	"thegozero/application/user/rpc/internal/svc"
	"thegozero/application/user/rpc/service"

	"github.com/zeromicro/go-zero/core/conf"
	coreservice "github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/service.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		service.RegisterUserServer(grpcServer, server.NewUserServer(ctx))

		if c.Mode == coreservice.DevMode || c.Mode == coreservice.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
