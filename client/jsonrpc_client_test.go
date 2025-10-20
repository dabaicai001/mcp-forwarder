package client

import (
	"fmt"
	"github.com/user/linux-command/utils"
	"testing"
)

func Test_extractJSON(t *testing.T) {
	data := utils.ExtractJSON(`data: {"data":"data:"}`)
	fmt.Println(data)
}
