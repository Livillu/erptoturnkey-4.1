package g050

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	"fmt"
	//"erptoturnkey-4.1/turnkey"
	"io/ioutil"
	"strings"
)

//整批上傳===============================================================
//"TI003=開立日期 TI019=確認碼(YNV) TI014=發票編號 TI013='2'企業用戶
//
func D0501S(date string) string {
	errmsg := ""
	var invoiceSearch = common.InvoiceSearch{}
	invoiceSearch.Tdate = date
	invoiceSearch.Tstuts = "V"
	invoiceSearch.Tb2w = "1"
	results := common.AllowanceLists(invoiceSearch)
	if results != "" {
		aresults := strings.Split(results, ",")
		for _, tmp := range aresults {
			//var searchparma = turnkey.Searchparma{"D0401", "", "", tmp, "C", "O"}
			//isExit := turnkey.GetTurnkeyValu(searchparma)
			//if isExit == nil || isExit.InvoiceNumber == "" {
			//	errmsg += "發票:" + tmp + "尚未上傳完成...\n"
			//} else {
			errmsg += D0501(tmp)
			//}
		}
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

func D0501(allowanceNumber string) string {
	Mig := "D0501"
	fsname := Mig + "-" + allowanceNumber + ".xml"
	var cancelAllowance = CancelAllowance{}
	hj := *cancelAllowance.View(allowanceNumber)
	errmsg := hj.Checked()
	if string(hj.CancelAllowanceNumber) != "" && errmsg == "" {
		hj.Head1 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
		hj.Head = "http://www.w3.org/2001/XMLSchema-instance"
		hj.Head2 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"

		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(hj); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		migpath := common.Uppack(Mig)
		if migpath != "" {
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	return errmsg
}
