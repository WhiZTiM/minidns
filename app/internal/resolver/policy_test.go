package resolver

import (
	"errors"
	"slices"
	"testing"

	"codeberg.org/miekg/dns"
)

func TestUDPFirst(t *testing.T) {
	failed := errors.New("failed")
	for _, tt := range []struct {
		name      string
		truncated bool
		err       error
		want      []string
	}{
		{name: "complete reply", want: []string{"udp"}},
		{name: "truncated reply", truncated: true, want: []string{"udp", "tcp"}},
		{name: "error", err: failed, want: []string{"udp"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			_, err := UDPFirst(func(network string) (*dns.Msg, error) {
				got = append(got, network)
				if tt.err != nil {
					return nil, tt.err
				}
				reply := new(dns.Msg)
				reply.Truncated = tt.truncated && network == "udp"
				return reply, nil
			})
			if !errors.Is(err, tt.err) {
				t.Errorf("error = %v, want %v", err, tt.err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("networks used = %v, want %v", got, tt.want)
			}
		})
	}
}
