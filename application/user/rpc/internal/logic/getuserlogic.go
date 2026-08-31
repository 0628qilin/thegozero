package logic

import (
	"context"

	"thegozero/application/user/rpc/internal/svc"
	"thegozero/application/user/rpc/service"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetUserLogic) GetUser(in *service.GetUserRequest) (*service.GetUserResponse, error) {
	// todo: add your logic here and delete this line
	l.Logger.Infof("GetUser, req: %v", in)
	return &service.GetUserResponse{}, nil
}
