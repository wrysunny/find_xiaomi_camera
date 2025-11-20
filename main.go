package pppp

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"net"
	"time"
)

const (
	MSG_LAN_SEARCH     = 0xf130
	MSG_LAN_SEARCH_EXT = 0xf132
	MSG_PUNCH_PKT      = 0xf141
)
// pppp protocol
func FindLocalDevice(localIP string) {
	localAddr, err := net.ResolveUDPAddr("udp4", fmt.Sprintf("%s:0", localIP))
	if err != nil {
		log.Fatal("Resolve local address failed,", err)
	}
	conn, err := net.ListenUDP("udp4", localAddr)
	if err != nil {
		log.Fatal("ListenUDP failed,", err)
	}
	defer conn.Close()

	localReallyPort := conn.LocalAddr().(*net.UDPAddr).Port
	log.Println("Local used port:", localReallyPort)
	// set write & read max buffer size
	conn.SetWriteBuffer(1024)
	conn.SetReadBuffer(1024)
	// set write & read timeout
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))

	remoteAddr := &net.UDPAddr{IP: net.IPv4bcast, Port: 32108}
	// broadcast msg is 4 byte
	bytesMSGLANSEARCH := make([]byte, 4)
	bytesMSGLANSEARCHExt := make([]byte, 4)
	binary.BigEndian.PutUint16(bytesMSGLANSEARCH, MSG_LAN_SEARCH)
	binary.BigEndian.PutUint16(bytesMSGLANSEARCHExt, MSG_LAN_SEARCH_EXT)
	conn.WriteToUDP(bytesMSGLANSEARCH, remoteAddr)
	conn.WriteToUDP(bytesMSGLANSEARCHExt, remoteAddr)
	//log.Println("Local address is:", conn.LocalAddr().String())

	buffer := make([]byte, 1024)
	for {
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		n, addr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				//log.Printf("Find device timeout.")
				break
			}
			if errors.Is(err, net.ErrClosed) {
				//log.Printf("Connection closed (use of closed network connection).")
				break
			}
			log.Println("ReadFromUDP failed,", err)
			continue
		}
		if n > 0 {
			log.Println("Find Local Device,", addr.String())
			deviceInfo(buffer[:n])
		}
	}

}

func deviceInfo(buffer []byte) {
	/*
		发送4字节的探测消息
		返回24字节消息 结构如下
		MSG_PUNCH_PKT   2 byte
		MSG_LEN			2 byte
		MSG_PAYLOAD {
			 prefix		8 byte
			 serial 	4 byte
			check_code  8 byte
		}
	*/
	if buffer[0] == 0xf1 {
		prefix := string(bytes.TrimRight(buffer[4:12], "\x00"))
		serial := binary.BigEndian.Uint32(buffer[12:16])
		check_code := string(bytes.TrimRight(buffer[16:22], "\x00"))
		log.Println(fmt.Sprintf("Device id: %s-%d-%s", prefix, serial, check_code))
	}
}
