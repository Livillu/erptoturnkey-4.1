package d040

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
//"TI003=開立日期 TI019=確認碼 TI014=發票編號 TI013='2'企業用戶
//
func D0401S(date string) string {
	errmsg := ""
	var invoiceSearch = common.InvoiceSearch{}
	invoiceSearch.Tdate = date
	invoiceSearch.Tstuts = "Y"
	invoiceSearch.Tb2w = "1"
	results := common.AllowanceLists(invoiceSearch)
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		/*var c = turnkey.TurnkeyMessage{}
		parmat := turnkey.SrarchMessage{"C0401", invoiceid, "", "", "C", "O"}
		isExit := c.View(parmat)
		if isExit == nil || isExit.InvoiceNumber == "" {
			errmsg += "發票:" + tmp + "尚未上傳完成...\n"
		} else {*/
		errmsg += D0401(tmp)
		//}
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

func D0401(allowanceNumber string) string {
	Mig := "D0401"
	fsname := Mig + "-" + allowanceNumber + ".xml"
	var allowance = Allowance{}
	hj, errmsg := allowance.View(allowanceNumber)
	if string(hj.Main.AllowanceNumber) != "" && errmsg == "" {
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
