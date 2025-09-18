package pcaplistener

import "github.com/google/gopacket"

type PacketObserver interface {
	Handle(packet gopacket.Packet)
}
