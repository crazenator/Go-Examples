package handlers

import (
	"fmt"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

type IPv4Handler struct{}

func (handle *IPv4Handler) Handle(packet gopacket.Packet) {
	var ipLayer gopacket.Layer

	// Fetch the layer
	if ipLayer = packet.Layer(layers.LayerTypeIPv4); ipLayer == nil {
		return
	}

	// Validate that ipLayer holds *layers.IPv4
	if ip, ok := ipLayer.(*layers.IPv4); ok {
		// Process IP layer packet
		fmt.Printf("[IP] version=%d src-ip=%s dst-ip=%s ",
			ip.Version, ip.SrcIP.String(), ip.DstIP.String())

		// Process IP options
		processIPv4Options(ip)
		fmt.Println("")
	}
}

func processIPv4Options(ip *layers.IPv4) {
	if ip.IHL == 5 {
		// No IPv4 options present in the packet
		return
	}

	// Process IPv4 option(s)
	fmt.Print("[ ")
	for option, _ := range ip.Options {
		fmt.Printf("option: %v \n", option)
	}
	fmt.Print("] ")
}
