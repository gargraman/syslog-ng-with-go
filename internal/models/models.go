package models

type RawMessage struct {
	MessageSourceHostName string `json:"rawsrchostname"`
	Rawmsg                string `json:"rawmsg"`
	Meta_sip4             string `json:"meta_sip4"`
	Meta_sp               int    `json:"meta_sp"`
	Program               string `json:"program"`
	RawmsgHostName        string `json:"rawmsghostname"`
	Meta_ts               int64  `json:"meta_ts"`
	Eventid               string `json:"_eventid"`
	CustomerID            string `json:"customer_id"`
}

type BatchInfo struct {
	ParsedEvents      int
	PerCustomerEvents int
	Reload            bool
	FileExists        bool
	FileEmpty         bool
	PatternDbPath     string
}

type WorkerId struct {
	ASINT    int
	ASSTRING string
}

type EventWrapper struct {
	Raw     *RawMessage
	Meta    map[string]interface{}
	Matched bool
	Error   error
}

type ReloadMessage struct {
	WorkerId int
	Wait     chan bool
	Options  interface{}
}

type WorkerMetrics struct {
	Processed    int64
	Matched      int64
	Unmatched    int64
	Errors       int64
	TotalLatency int64
}
