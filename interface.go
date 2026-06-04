package channelz

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/channelz/grpc_channelz_v1"
	"google.golang.org/grpc/channelz/service"
)

// Interface is the set of methods we need to render our webpages.
type Interface = grpc_channelz_v1.ChannelzServer

// ThisProcess returns an Interface that inspects the current process.
func ThisProcess() Interface {
	var c capture
	service.RegisterChannelzServiceToServer(&c)
	if c.impl == nil {
		panic("channelz.service.RegisterChannelzServiceToServer didn't register grpc.channelz.v1.Channelz")
	}
	return c.impl
}

type capture struct {
	impl grpc_channelz_v1.ChannelzServer
}

func (c *capture) RegisterService(desc *grpc.ServiceDesc, impl any) {
	if desc.ServiceName != "grpc.channelz.v1.Channelz" {
		return
	}
	c.impl = impl.(grpc_channelz_v1.ChannelzServer)
}

// RemoteClient uses the given ClientConn to talk to a remote gRPC server exposing grpc.channelz.v1.Channelz.
func RemoteClient(cc *grpc.ClientConn) Interface {
	return remote{grpc_channelz_v1.NewChannelzClient(cc)}
}

// remote implements Interface.
type remote struct {
	c grpc_channelz_v1.ChannelzClient
}

func (r remote) GetTopChannels(ctx context.Context, req *grpc_channelz_v1.GetTopChannelsRequest) (*grpc_channelz_v1.GetTopChannelsResponse, error) {
	return r.c.GetTopChannels(ctx, req)
}

func (r remote) GetServers(ctx context.Context, req *grpc_channelz_v1.GetServersRequest) (*grpc_channelz_v1.GetServersResponse, error) {
	return r.c.GetServers(ctx, req)
}

func (r remote) GetServer(ctx context.Context, req *grpc_channelz_v1.GetServerRequest) (*grpc_channelz_v1.GetServerResponse, error) {
	return r.c.GetServer(ctx, req)
}

func (r remote) GetServerSockets(ctx context.Context, req *grpc_channelz_v1.GetServerSocketsRequest) (*grpc_channelz_v1.GetServerSocketsResponse, error) {
	return r.c.GetServerSockets(ctx, req)
}

func (r remote) GetChannel(ctx context.Context, req *grpc_channelz_v1.GetChannelRequest) (*grpc_channelz_v1.GetChannelResponse, error) {
	return r.c.GetChannel(ctx, req)
}

func (r remote) GetSubchannel(ctx context.Context, req *grpc_channelz_v1.GetSubchannelRequest) (*grpc_channelz_v1.GetSubchannelResponse, error) {
	return r.c.GetSubchannel(ctx, req)
}

func (r remote) GetSocket(ctx context.Context, req *grpc_channelz_v1.GetSocketRequest) (*grpc_channelz_v1.GetSocketResponse, error) {
	return r.c.GetSocket(ctx, req)
}
