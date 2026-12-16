package ingest

import (
	"context"
	"log/slog"
	"net"
)

// ServePacket reads metricsd/statsd UDP datagrams until ctx is done.
// Parse and name errors are counted and dropped. They do not stop ingest.
func ServePacket(ctx context.Context, pc net.PacketConn, sink Sink, log *slog.Logger) error {
	if log == nil {
		log = slog.Default()
	}
	go func() {
		<-ctx.Done()
		_ = pc.Close()
	}()
	buf := make([]byte, 65535)
	for {
		n, _, err := pc.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Error("udp read", "err", err)
			continue
		}
		ok, bad := ParsePacket(buf[:n])
		if bad > 0 {
			if r, yes := sink.(Rejecter); yes {
				r.RejectN("protocol", bad)
			}
		}
		for _, m := range ok {
			if err := Apply(sink, m); err != nil {
				log.Debug("udp drop", "name", m.Name, "err", err)
			}
		}
	}
}

// ListenUDP binds addr (default :8125) and serves until ctx is done.
func ListenUDP(ctx context.Context, addr string, sink Sink, log *slog.Logger) error {
	if addr == "" {
		addr = ":8125"
	}
	pc, err := net.ListenPacket("udp", addr)
	if err != nil {
		return err
	}
	defer pc.Close()
	if log != nil {
		log.Info("udp listen", "addr", pc.LocalAddr().String())
	}
	return ServePacket(ctx, pc, sink, log)
}
