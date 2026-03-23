package data

import "database/sql"

type IData interface {
	NewTunnelAddrData() ITunnelAddrData
	NewTunnelAppData() ITunnelAppData
	NewTunnelServerData() ITunnelServerData
}

type data struct {
	db *sql.DB
}

func NewData(db *sql.DB) IData {
	return &data{
		db: db,
	}
}
