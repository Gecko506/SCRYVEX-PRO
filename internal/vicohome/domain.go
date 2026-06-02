package vicohome

import "io"

// SDPPayload is the JSON structure for SDP offer/answer messages.
type SDPPayload struct {
	Type string `json:"type"`
	SDP  string `json:"sdp"`
}

// ICECandidatePayload is the JSON structure for ICE candidate messages.
type ICECandidatePayload struct {
	SDPMid        string `json:"sdpMid"`
	SDPMLineIndex int    `json:"sdpMLineIndex"`
	Candidate     string `json:"candidate"`
}

// Ticket holds signaling credentials and ICE server configuration returned by the API.
type Ticket struct {
	TraceID            string      `json:"traceId"`
	GroupID            string      `json:"groupId"`
	Role               string      `json:"role"`
	ID                 string      `json:"id"`
	ICEServers         []ICEServer `json:"iceServer"`
	SignalServer       string      `json:"signalServer"`
	SignalServerIP     string      `json:"signalServerIpAddress"`
	Sign               string      `json:"sign"`
	SignalPingInterval int         `json:"signalPingInterval"`
	MaxAllocationLimit int         `json:"maxAllocationLimit"`
	AppStopLiveTimeout int         `json:"appStopLiveTimeout"`
	DeviceSleepTimeout int         `json:"deviceSleepTimeout"`
	Time               int64       `json:"time"`
	ExpirationTime     int64       `json:"expirationTime"`
	WebsocketPath      string      `json:"websocketPath"`
	AccessToken        string      `json:"accessToken"`
	RealCxSerialNumber *string     `json:"realCxSerialNumber"`
	CountryNo          *string     `json:"countryNo"`
}

// ICEServer holds STUN/TURN server configuration.
type ICEServer struct {
	URL        string `json:"url"`
	Username   string `json:"username"`
	Credential string `json:"credential"`
	IPAddress  string `json:"ipAddress"`
}

// TicketFetcher retrieves signaling credentials from the API.
type TicketFetcher interface {
	FetchTicket(jwt, serialNumber string) (*Ticket, error)
}

// Signaler manages the WebSocket signaling connection.
type Signaler interface {
	Connect() error
	SendJoinLive()
	SendSDPOffer(sdp string)
	SendICECandidate(sdpMid string, sdpMLineIndex int, candidate string)
	Close()
}

// Handler receives signaling events.
type Handler interface {
	OnAuthSuccess()
	OnPeerIn()
	OnPeerOut()
	OnSDPAnswer(sdp SDPPayload)
	OnRemoteICECandidate(candidate ICECandidatePayload)
}

// Peer manages the WebRTC peer connection.
type Peer interface {
	AddTransceivers() error
	SetOnTrack(videoOut io.Writer)
	SetOnICECandidate(send func(sdpMid string, sdpMLineIndex int, candidate string))
	CreateOffer() (string, error)
	SetRemoteDescription(sdp SDPPayload) error
	AddRemoteICECandidate(candidate ICECandidatePayload) error
	Close()
}
