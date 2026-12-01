package model

import "time"

type StatusSettings struct {
	Enabled           bool   `json:"enabled"`
	MOTD              string `json:"motd"`
	DisplayedVersion  string `json:"displayed_version"`
	ConnectionMessage string `json:"connection_message"`
}

type Settings struct {
	Installing StatusSettings `json:"installing"`
	Starting   StatusSettings `json:"starting"`
	Stopping   StatusSettings `json:"stopping"`
	Offline    StatusSettings `json:"offline"`
	Suspended  StatusSettings `json:"suspended"`
}

type Allocation struct {
	UUID string `json:"uuid"`
	IP   string `json:"ip"`
	Port uint16 `json:"port"`
}

type Server struct {
	UUID        string       `json:"uuid"`
	EggUUID     string       `json:"egg_uuid"`
	PanelState  string       `json:"panel_state"`
	Allocations []Allocation `json:"allocations"`
}

type Snapshot struct {
	Version        int       `json:"version"`
	NodeUUID       string    `json:"node_uuid"`
	Settings       Settings  `json:"settings"`
	FaviconDataURI string    `json:"favicon_data_uri"`
	Servers        []Server  `json:"servers"`
	ReceivedAt     time.Time `json:"-"`
}

type RuntimeState struct {
	Running  bool
	Stopping bool
	Targets  map[uint16]string
}
