package handlers

import (
	"fmt"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

type TCPHandler struct{}

func (handle *TCPHandler) Handle(packet gopacket.Packet) {
	var tcpLayer gopacket.Layer

	// Fetch the layer
	if tcpLayer = packet.Layer(layers.LayerTypeTCP); tcpLayer == nil {
		return
	}

	// Validate that tcpLayer holds *layers.TCP
	if tcp, ok := tcpLayer.(*layers.TCP); ok {
		// Process TCP layer packet
		fmt.Printf("[TCP] src-port=%d dst-port=%d payload-length=%d\n",
			tcp.SrcPort, tcp.DstPort, len(tcp.Contents))
	}
}
