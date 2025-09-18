package pcaplistener

import (
	"sync"

	"github.com/google/gopacket"
	"github.com/google/gopacket/pcap"
)

type PcapListener struct {
	handle    *pcap.Handle
	observers map[gopacket.LayerType]PacketObserver
	mu        sync.RWMutex
}

var instance *PcapListener
var once sync.Once

func GetInstance() *PcapListener {
	once.Do(func() {
		instance = &PcapListener{
			// allocate observers map
			observers: make(map[gopacket.LayerType]PacketObserver),
		}
	})
	return instance
}

func (p *PcapListener) RegisterObserver(layer gopacket.LayerType, observer PacketObserver) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Register observer for the layer, allow overwrite observer
	p.observers[layer] = observer
}

func (p *PcapListener) StartLive(runAsyn bool, interfaceName string) error {
	var err error

	const snaplen = 1600
	const promiscous = true
	const timeout = pcap.BlockForever

	// Open interface for live packet capture
	if p.handle, err = pcap.OpenLive(interfaceName, snaplen, promiscous, timeout); err != nil {
		return err
	}

	if runAsyn {
		go p.captureLoop()
	} else {
		p.captureLoop()
	}

	return nil
}

func (p *PcapListener) StartOffline(runAsyn bool, pcapFile string) error {
	var err error

	// Open file for offline packet analysis
	p.handle, err = pcap.OpenOffline(pcapFile)
	if err != nil {
		return err
	}

	if runAsyn {
		go p.captureLoop()
	} else {
		p.captureLoop()
	}

	return nil
}

func (p *PcapListener) captureLoop() {
	// Create packet data source
	packetSource := gopacket.NewPacketSource(p.handle, p.handle.LinkType())

	// Traverse packets
	for packet := range packetSource.Packets() {
		// Traverse layer(s) in a packet
		for _, layer := range packet.Layers() {
			p.mu.RLock()
			observer, ok := p.observers[layer.LayerType()]
			p.mu.RUnlock()
			if ok {
				observer.Handle(packet)
			}
		}
	}
}
