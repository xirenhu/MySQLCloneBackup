package common

import (
	"github.com/bwmarrin/snowflake"
	"log"
)

func GenGlobalID() (int64, error) {
	node, err := snowflake.NewNode(1)
	if err != nil {
		log.Println(err)
		return 0, err
	}
	id := node.Generate().Int64()
	return id, nil
}
