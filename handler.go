package channelz

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/netip"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/Jille/convreq"
	"github.com/Jille/convreq/respond"
	"google.golang.org/grpc/channelz/grpc_channelz_v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

//go:embed templates/*
var templates embed.FS

// MuxLike is the interface that describes what [Handle] needs from a mux.
// Notable [http.ServeMux] implements this interface.
type MuxLike interface {
	Handle(path string, handler http.Handler)
}

// Handle registers our HTTP handlers to your mux.
// Commonly called as:
//
//	channelz.Handle(http.DefaultServeMux, "/channelz/", channelz.ThisProcess())
func Handle(mux MuxLike, pathPrefix string, i Interface) {
	pathPrefix = strings.TrimSuffix(pathPrefix, "/")
	c := injectClient(i)
	mux.Handle(pathPrefix+"/{$}", convreq.Wrap(renderIndexPage, c, injectTemplate("index.html")))
	mux.Handle(pathPrefix+"/channel/{id}/{$}", convreq.Wrap(renderChannelPage, c, injectTemplate("channel.html"), injectID()))
	mux.Handle(pathPrefix+"/subchannel/{id}/{$}", convreq.Wrap(renderSubchannelPage, c, injectTemplate("subchannel.html"), injectID()))
	mux.Handle(pathPrefix+"/servers/{$}", convreq.Wrap(renderServersPage, c, injectTemplate("servers.html")))
	mux.Handle(pathPrefix+"/server/{id}/{$}", convreq.Wrap(renderServerPage, c, injectTemplate("server.html"), injectID()))
	mux.Handle(pathPrefix+"/socket/{id}/{$}", convreq.Wrap(renderSocketPage, c, injectTemplate("socket.html"), injectID()))
}

var funcMap = template.FuncMap{
	"add": func(a, b int64) int64 {
		return a + b
	},
	"sub": func(a, b int64) int64 {
		return a - b
	},
	"showPercentage": func(a, b int64) string {
		if b == 0 {
			return ""
		}
		return " (" + strconv.FormatFloat(float64(a)/float64(b)*100, 'f', -1, 64) + "%)"
	},
	"formatTime": func(ts *timestamppb.Timestamp) string {
		if ts == nil {
			return ""
		}
		return ts.AsTime().In(time.Local).Format("2006-01-02 15:04:05.999999 MST")
	},
	"formatAddress": func(a *grpc_channelz_v1.Address) string {
		if a == nil {
			return "<nil>"
		}
		switch x := a.Address.(type) {
		case *grpc_channelz_v1.Address_TcpipAddress:
			if ip, ok := netip.AddrFromSlice(x.TcpipAddress.IpAddress); ok {
				return "TCP/IP: " + netip.AddrPortFrom(ip, uint16(x.TcpipAddress.Port)).String()
			}
		case *grpc_channelz_v1.Address_UdsAddress_:
			return "unix://" + x.UdsAddress.Filename
		}
		return a.String()
	},
	"formatSecurity": func(s *grpc_channelz_v1.Security) string {
		if s == nil {
			return "<nil>"
		}
		switch m := s.Model.(type) {
		case *grpc_channelz_v1.Security_Tls_:
			if m.Tls.GetStandardName() != "" {
				return "TLS: " + m.Tls.GetStandardName()
			} else if m.Tls.GetOtherName() != "" {
				return "TLS: " + m.Tls.GetOtherName()
			}
		}
		return s.String()
	},
}

func injectTemplate(name string) convreq.WrapOption {
	b, err := fs.ReadFile(templates, "templates/"+name)
	if err != nil {
		panic("channelz: missing template from embed: " + err.Error())
	}
	t := template.Must(template.New(name).Funcs(funcMap).Parse(string(b)))
	v := reflect.ValueOf(t)
	return convreq.WithParameterType(reflect.TypeFor[*template.Template](), func(http.ResponseWriter, *http.Request) (reflect.Value, convreq.HttpResponse) {
		return v, nil
	})
}

func injectClient(i Interface) convreq.WrapOption {
	return convreq.WithParameterType(reflect.TypeFor[Interface](), func(http.ResponseWriter, *http.Request) (reflect.Value, convreq.HttpResponse) {
		return reflect.ValueOf(i), nil
	})
}

func injectID() convreq.WrapOption {
	return convreq.WithParameterType(reflect.TypeFor[int64](), func(w http.ResponseWriter, req *http.Request) (reflect.Value, convreq.HttpResponse) {
		id, err := strconv.ParseInt(req.PathValue("id"), 10, 64)
		if err != nil {
			return reflect.Value{}, respond.NotFound("bad ID")
		}
		return reflect.ValueOf(int64(id)), nil
	})
}

var mainTemplate = func() *template.Template {
	b, err := fs.ReadFile(templates, "templates/main.html")
	if err != nil {
		panic("channelz: missing template from embed: " + err.Error())
	}
	return template.Must(template.New("main.html").Funcs(funcMap).Parse(string(b)))
}()

func renderWrappedTemplate(tpl *template.Template, data any) convreq.HttpResponse {
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return respond.Error(fmt.Errorf("failed to render template: %v", err))
	}
	return respond.RenderTemplate(mainTemplate, template.HTML(buf.String()))
}

func renderIndexPage(ctx context.Context, req *http.Request, client Interface, tpl *template.Template) convreq.HttpResponse {
	// TODO: Pagination
	resp, err := client.GetTopChannels(ctx, &grpc_channelz_v1.GetTopChannelsRequest{
		MaxResults: 100,
	})
	if err != nil {
		return respondError(err)
	}
	return renderWrappedTemplate(tpl, resp)
}

func renderServersPage(ctx context.Context, req *http.Request, client Interface, tpl *template.Template) convreq.HttpResponse {
	// TODO: Pagination
	resp, err := client.GetServers(ctx, &grpc_channelz_v1.GetServersRequest{
		MaxResults: 100,
	})
	if err != nil {
		return respondError(err)
	}
	return renderWrappedTemplate(tpl, resp)
}

func renderChannelPage(ctx context.Context, req *http.Request, client Interface, tpl *template.Template, id int64) convreq.HttpResponse {
	resp, err := client.GetChannel(ctx, &grpc_channelz_v1.GetChannelRequest{
		ChannelId: id,
	})
	if err != nil {
		return respondError(err)
	}
	return renderWrappedTemplate(tpl, resp)
}

func renderSubchannelPage(ctx context.Context, req *http.Request, client Interface, tpl *template.Template, id int64) convreq.HttpResponse {
	resp, err := client.GetSubchannel(ctx, &grpc_channelz_v1.GetSubchannelRequest{
		SubchannelId: id,
	})
	if err != nil {
		return respondError(err)
	}
	return renderWrappedTemplate(tpl, resp)
}

func renderServerPage(ctx context.Context, req *http.Request, client Interface, tpl *template.Template, id int64) convreq.HttpResponse {
	resp, err := client.GetServer(ctx, &grpc_channelz_v1.GetServerRequest{
		ServerId: id,
	})
	if err != nil {
		return respondError(err)
	}
	return renderWrappedTemplate(tpl, resp)
}

func renderSocketPage(ctx context.Context, req *http.Request, client Interface, tpl *template.Template, id int64) convreq.HttpResponse {
	resp, err := client.GetSocket(ctx, &grpc_channelz_v1.GetSocketRequest{
		SocketId: id,
	})
	if err != nil {
		return respondError(err)
	}
	return renderWrappedTemplate(tpl, resp)
}

func respondError(err error) convreq.HttpResponse {
	switch status.Code(err) {
	case codes.NotFound:
		return respond.NotFound(err.Error())
	default:
		return respond.Error(err)
	}
}
