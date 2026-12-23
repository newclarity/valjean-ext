//stability:spec v0.1

// Package vjplugin runs an extension as a hashicorp/go-plugin program, which
// Valjean starts once and calls many times.
package vjplugin

import (
	"context"
	"encoding/json/v2"
	"io"
	"os"
	"sync"
	"time"

	"github.com/hashicorp/go-hclog"
	plugin "github.com/hashicorp/go-plugin"
	vjext "github.com/newclarity/valjean-ext"
	"github.com/newclarity/valjean-ext/vjexec"
	"google.golang.org/grpc"
)

// PluginName is the name the service has in go-plugin's plugin sets.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const PluginName = "extension"

// MaxMessage is the largest message either side accepts, in bytes.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const MaxMessage = 64 << 20

// Handshake is what the two programs check before they talk. The cookie isn't
// a secret: it only stops someone from starting a plugin by hand.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
var Handshake = plugin.HandshakeConfig{
	MagicCookieKey:   "VALJEAN_PLUGIN",
	MagicCookieValue: "24601",
}

// Serve runs the extension as a plugin until Valjean stops it. Call it from
// main:
//
//	func main() { vjplugin.Serve(&gallery.Extension{}) }
//
// The program also answers as an exec program, so commands that need the
// user's terminal work.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func Serve(ext vjext.Extension) {
	var err error

	if os.Getenv(Handshake.MagicCookieKey) != Handshake.MagicCookieValue || len(os.Args) > 1 {
		serveExec(ext)
	}
	err = vjext.Check(ext)
	if err != nil {
		serveExec(ext) // It prints what is wrong and exits.
	}
	go exitWithParent()
	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: Handshake,
		VersionedPlugins: map[int]plugin.PluginSet{
			vjext.PluginVersion1: {PluginName: &server{ext: ext}},
		},
		GRPCServer: func(opts []grpc.ServerOption) *grpc.Server {
			return plugin.DefaultGRPCServer(append(opts, grpc.MaxRecvMsgSize(MaxMessage), grpc.MaxSendMsgSize(MaxMessage)))
		},
		Logger: hclog.NewNullLogger(),
	})
}

// exitWithParent ends the program when Valjean is gone without having stopped
// it, as after a crash. On Windows a parent's ID never changes, so there this
// does nothing.
func exitWithParent() {
	var parent int

	parent = os.Getppid()
	for os.Getppid() == parent {
		time.Sleep(parentCheck)
	}
	os.Exit(1)
}

// parentCheck is how often a plugin looks whether Valjean still runs.
const parentCheck = 2 * time.Second

func serveExec(ext vjext.Extension) {
	var code int

	code = vjexec.Run(context.Background(), ext, map[string][]int{
		vjext.PluginProtocol: {vjext.PluginVersion1},
		vjext.ExecProtocol:   {vjext.ExecVersion1},
	}, vjexec.Args{
		Words:  os.Args[1:],
		Getenv: os.Getenv,
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	})
	os.Exit(code)
}

// server serves one extension over gRPC.
type server struct {
	plugin.NetRPCUnsupportedPlugin
	ext vjext.Extension
}

var (
	_ plugin.GRPCPlugin = (*server)(nil)
	_ service           = (*server)(nil)
)

// GRPCServer registers the service with go-plugin's server.
func (s *server) GRPCServer(_ *plugin.GRPCBroker, reg *grpc.Server) error {
	reg.RegisterService(&serviceDesc, s)
	return nil
}

// GRPCClient is Valjean's side, which Valjean has itself.
func (s *server) GRPCClient(context.Context, *plugin.GRPCBroker, *grpc.ClientConn) (any, error) {
	return nil, errServerOnly
}

func (s *server) call(ctx context.Context, in *Envelope) (out *Envelope, err error) {
	var req vjext.Request
	var reply vjext.Reply
	var data []byte

	err = json.Unmarshal(in.Value, &req)
	if err != nil {
		reply.Error = &vjext.ReplyError{Code: vjext.BadRequestCode, Message: err.Error()}
	}
	if err == nil {
		reply = vjext.Answer(ctx, s.ext, req, vjext.CommandIO{})
	}
	data, err = json.Marshal(reply)
	return &Envelope{Value: data}, err
}

func (s *server) run(stream grpc.ServerStream) (err error) {
	var first vjext.HostMessage
	var c *conversation
	var reply vjext.Reply

	c = &conversation{stream: stream}
	first, err = c.receive()
	if err != nil {
		goto end
	}
	if first.Request == nil {
		err = c.send(vjext.PluginMessage{Reply: &vjext.Reply{
			Error: &vjext.ReplyError{Code: vjext.BadRequestCode, Message: "the first message has no request"},
		}})
		goto end
	}
	reply = vjext.Answer(stream.Context(), s.ext, *first.Request, vjext.CommandIO{
		Stdin:  (*stdin)(c),
		Stdout: output(func(p []byte) error { return c.send(vjext.PluginMessage{Stdout: p}) }),
		Stderr: output(func(p []byte) error { return c.send(vjext.PluginMessage{Stderr: p}) }),
	})
	err = c.send(vjext.PluginMessage{Reply: &reply})
end:
	return err
}

// conversation is one run of a command.
type conversation struct {
	stream  grpc.ServerStream
	sending sync.Mutex
	reading sync.Mutex
	unread  []byte
	eof     bool
}

func (c *conversation) send(m vjext.PluginMessage) (err error) {
	var data []byte

	data, err = json.Marshal(m)
	if err != nil {
		goto end
	}
	c.sending.Lock()
	err = c.stream.SendMsg(&Envelope{Value: data})
	c.sending.Unlock()
end:
	return err
}

func (c *conversation) receive() (m vjext.HostMessage, err error) {
	var in Envelope

	err = c.stream.RecvMsg(&in)
	if err != nil {
		goto end
	}
	err = json.Unmarshal(in.Value, &m)
end:
	return m, err
}

// maxChunk is the most output one message carries.
const maxChunk = 1 << 20

// output sends what is written to the user's terminal.
type output func([]byte) error

func (o output) Write(p []byte) (n int, err error) {
	var chunk []byte

	for n < len(p) {
		chunk = p[n:min(len(p), n+maxChunk)]
		err = o(chunk)
		if err != nil {
			break
		}
		n += len(chunk)
	}
	return n, err
}

// stdin reads the user's input, asking Valjean for it only when the extension
// reads.
type stdin conversation

func (s *stdin) Read(p []byte) (n int, err error) {
	var c *conversation
	var m vjext.HostMessage

	c = (*conversation)(s)
	c.reading.Lock()
	defer c.reading.Unlock()
	if len(p) == 0 {
		goto end
	}
	for len(c.unread) == 0 && !c.eof {
		err = c.send(vjext.PluginMessage{Read: min(len(p), maxChunk)})
		if err != nil {
			goto end
		}
		m, err = c.receive()
		if err != nil {
			goto end
		}
		c.unread = m.Stdin
		c.eof = m.EOF
	}
	n = copy(p, c.unread)
	c.unread = c.unread[n:]
	if n == 0 {
		err = io.EOF
	}
end:
	return n, err
}
