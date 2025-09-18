package handlers

import (
	"fmt"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

type UDPHandler struct{}

func (handle *UDPHandler) Handle(packet gopacket.Packet) {
	var udpLayer gopacket.Layer

	// Fetch the layer
	if udpLayer = packet.Layer(layers.LayerTypeUDP); udpLayer == nil {
		return
	}

	// Validate that udpLayer holds *layers.UDP
	if udp, ok := udpLayer.(*layers.UDP); ok {
		// Process UDP layer packet
		fmt.Printf("[UDP] src-port=%d dst-port=%d payload-length=%d\n",
			udp.SrcPort, udp.DstPort, len(udp.Contents))
	}
}
