package pcaplistener

import (
	"design_patterns/pcaplistener/handlers"
	"fmt"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

// Define type for a method returning PacketObserver
type HandlerFactory func() PacketObserver

// Map holding HandlerFactory for respective layer
var handlerFactories = map[gopacket.LayerType]HandlerFactory{
	layers.LayerTypeIPv4: func() PacketObserver { return &handlers.IPv4Handler{} },
	layers.LayerTypeTCP:  func() PacketObserver { return &handlers.TCPHandler{} },
	layers.LayerTypeUDP:  func() PacketObserver { return &handlers.UDPHandler{} },
}

func (p *PcapListener) RegisterDefaultHandlers() error {
	// Traverse entries in the map
	for layerType, factory := range handlerFactories {
		// Create the PacketObserver for the layer
		handler := factory()
		if handler == nil {
			return fmt.Errorf("failed to create handler for %s", layerType.String())
		}

		// Register observer for the layer
		p.RegisterObserver(layerType, handler)
	}

	return nil
}
