package c040

import (
	"erptoturnkey-3.2/a010"
	"erptoturnkey-3.2/common"
	"erptoturnkey-3.2/turnkey"
	"fmt"
	"reflect"
	//"strconv"
	//"time"
)

func XlsxImport(mig, pathname string) {
	switch mig {
	case "A0101":
		A0101(pathname)
		break
	}
}
func A0101(pathname string) {

}
