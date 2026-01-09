package ssh

import (
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/zhinea/ssh-port-forwardr/logger"
	"github.com/zhinea/ssh-port-forwardr/models"
	"golang.org/x/crypto/ssh"
)

type Tunnel struct {
	Config   models.ForwardConfig
	Listener net.Listener
	Client   *ssh.Client
	Quit     chan struct{}
}

type Manager struct {
	Tunnels map[string]*Tunnel // Map ForwardConfig.ID -> Tunnel
	Logger  *logger.Logger
}

func NewManager(log *logger.Logger) *Manager {
	return &Manager{
		Tunnels: make(map[string]*Tunnel),
		Logger:  log,
	}
}

func (m *Manager) StartTunnel(server models.Server, forward models.ForwardConfig) error {
	if _, exists := m.Tunnels[forward.ID]; exists {
		return fmt.Errorf("tunnel already active")
	}

	m.Logger.Infof("Starting tunnel %d -> %s:%d via %s...", forward.LocalPort, forward.RemoteHost, forward.RemotePort, server.Host)

	// 1. Setup SSH Client Config
	sshConfig := &ssh.ClientConfig{
		User:            server.User,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // For simplicity, in prod we should verify
		Timeout:         10 * time.Second,
	}

	if server.AuthType == "password" {
		sshConfig.Auth = []ssh.AuthMethod{
			ssh.Password(server.Password),
		}
	} else if server.AuthType == "key" {
		key, err := os.ReadFile(server.KeyPath)
		if err != nil {
			m.Logger.Errorf("Failed to read key: %v", err)
			return fmt.Errorf("unable to read private key: %v", err)
		}
		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			m.Logger.Errorf("Failed to parse key: %v", err)
			return fmt.Errorf("unable to parse private key: %v", err)
		}
		sshConfig.Auth = []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		}
	} else {
		return fmt.Errorf("unknown auth type: %s", server.AuthType)
	}

	// 2. Connect to SSH Server
	addr := net.JoinHostPort(server.Host, strconv.Itoa(server.Port))
	client, err := ssh.Dial("tcp", addr, sshConfig)
	if err != nil {
		m.Logger.Errorf("SSH Connection failed: %v", err)
		return fmt.Errorf("failed to dial: %v", err)
	}

	// 3. Setup Local Listener
	localAddr := fmt.Sprintf("localhost:%d", forward.LocalPort)
	listener, err := net.Listen("tcp", localAddr)
	if err != nil {
		client.Close()
		m.Logger.Errorf("Local listen failed: %v", err)
		return fmt.Errorf("failed to listen on local port %d: %v", forward.LocalPort, err)
	}

	tunnel := &Tunnel{
		Config:   forward,
		Listener: listener,
		Client:   client,
		Quit:     make(chan struct{}),
	}
	m.Tunnels[forward.ID] = tunnel

	m.Logger.Infof("Tunnel established! localhost:%d -> %s:%d", forward.LocalPort, forward.RemoteHost, forward.RemotePort)

	// 4. Start Forwarding Loop
	go func() {
		for {
			localConn, err := listener.Accept()
			if err != nil {
				select {
				case <-tunnel.Quit:
					return
				default:
					// fmt.Printf("Accept error: %v\n", err)
					continue
				}
			}
			m.Logger.Infof("New connection on port %d", forward.LocalPort)
			go m.handleForward(client, localConn, forward.RemoteHost, forward.RemotePort)
		}
	}()

	return nil
}

func (m *Manager) StopTunnel(forwardID string) error {
	tunnel, exists := m.Tunnels[forwardID]
	if !exists {
		return fmt.Errorf("tunnel not found")
	}

	m.Logger.Infof("Stopping tunnel on port %d...", tunnel.Config.LocalPort)
	close(tunnel.Quit)
	tunnel.Listener.Close()
	tunnel.Client.Close()
	delete(m.Tunnels, forwardID)
	m.Logger.Info("Tunnel stopped.")
	return nil
}

func (m *Manager) handleForward(client *ssh.Client, localConn net.Conn, remoteHost string, remotePort int) {
	defer localConn.Close()

	remoteAddr := fmt.Sprintf("%s:%d", remoteHost, remotePort)
	remoteConn, err := client.Dial("tcp", remoteAddr)
	if err != nil {
		m.Logger.Errorf("Remote dial error: %v", err)
		return
	}
	defer remoteConn.Close()

	// Bidirectional copy
	chDone := make(chan struct{})

	go func() {
		io.Copy(localConn, remoteConn)
		chDone <- struct{}{}
	}()

	go func() {
		io.Copy(remoteConn, localConn)
		chDone <- struct{}{}
	}()

	<-chDone
}
