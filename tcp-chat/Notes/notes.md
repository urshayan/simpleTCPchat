# A simple Chat Application in GO

## How TCP Works?
- TCP stands for transmission control protocol and is the core protocol of the internet
- it operates at transport layer

###  Client                    Server
  |                          |
  |------- SYN ----------->  |   "I want to connect"
  |                          |
  |<------ SYN-ACK --------  |   "OK, I acknowledge"
  |                          |
  |------- ACK ----------->  |   "Great, let's talk"
  |                          |
  |<====== DATA ==========>  |   Now data flows

 - Before any data is sent a connection must be established this happens via A 3WAY handshake

## Other properties of TCP
- TCP guarantees that packets arrive, and in the correct order, 
- if a packet is lost it retransmits it again

- TCP does'nt send messages it sends a continous stream of bytes
- FULL DUPLIX : Both sides can send and recieve simultaneously over the same conn

## What Are Sockets?
- a software abstraction that represents one end of a network connection
- IP Address  +  Port  =  Socket Endpoint
- 192.168.1.1    8080  

###  When two machines connect , you have two scokets forming a pair
[Client Socket]  <------TCP connection------>  [Server Socket]
127.0.0.1:54321                                127.0.0.1:8080
  (random port)                                (known port)

- The server listens on a known port, the client port is assigned by the OS

### But How Does a server can handles multiple clients?
