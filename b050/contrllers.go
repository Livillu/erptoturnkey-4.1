package b050

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	//"erptoturnkey-4.1/turnkey"
	"fmt"
	"io/ioutil"
	"strings"
)

//整批上傳===============================================================
//"TI003=開立日期 TI019=確認碼(YNV) TI014=發票編號 TI013='2'企業用戶
//買方將賣方所開折讓單作廢
func B0501S(date string) string {
	errmsg := ""
	var invoiceSearch = common.InvoiceSearch{}
	invoiceSearch.Tdate = date
	invoiceSearch.Tstuts = "V"
	invoiceSearch.Tb2w = "2"

	results := common.AllowanceLists(invoiceSearch)
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		/*parmat := turnkey.SrarchMessage{"B0401", tmp, "", "", "C", "O"}
		var c = turnkey.TurnkeyMessage{}
		pa := c.View(parmat)
		if pa.InvoiceNumber == "" {
			errmsg += "發票[" + string(pa.InvoiceNumber) + "]:尚未上傳完成...\n"
		} else {
			errmsg += B0501(pa.InvoiceNumber)
		}*/
		errmsg += B0501A(tmp)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}
func B0501I(invoicNumber string) string {
	Mig := "B0501"
	errmsg := ""
	var cancelAllowance = CancelAllowance{}
	ci := *cancelAllowance.ViewSellerI(invoicNumber)
	if ci.CancelAllowanceNumber != "" {
		errmsg = ci.Checked()
		if errmsg == "" {
			ci.Head1 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
			ci.Head = "http://www.w3.org/2001/XMLSchema-instance"
			ci.Head2 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"

			w := &bytes.Buffer{}
			w.Write(common.Msg)
			enc := xml.NewEncoder(w)
			enc.Indent("", "  ")
			if err := enc.Encode(ci); err != nil {
				panic(err)
			}
			tmp, _ := ioutil.ReadAll(w)
			fsname := Mig + "-" + invoicNumber + ".xml"
			migpath := common.Uppack(Mig)
			if migpath != "" {
				ioutil.WriteFile(migpath+fsname, tmp, 0644)
			} else {
				errmsg += "路徑不存在!!!!!"
			}
		}
	} else {
		errmsg = "查無資料!!!!\n"
	}
	return errmsg
}

func B0501A(allowanceNumber string) string {
	Mig := "B0501"
	errmsg := ""
	var cancelAllowance = CancelAllowance{}
	ci := *cancelAllowance.ViewSellerA(allowanceNumber)
	if ci.CancelAllowanceNumber != "" {
		errmsg = ci.Checked()
		if errmsg == "" {
			ci.Head1 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
			ci.Head = "http://www.w3.org/2001/XMLSchema-instance"
			ci.Head2 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"

			w := &bytes.Buffer{}
			w.Write(common.Msg)
			enc := xml.NewEncoder(w)
			enc.Indent("", "  ")
			if err := enc.Encode(ci); err != nil {
				panic(err)
			}
			tmp, _ := ioutil.ReadAll(w)
			fsname := Mig + "-" + allowanceNumber + ".xml"
			migpath := common.Uppack(Mig)
			if migpath != "" {
				ioutil.WriteFile(migpath+fsname, tmp, 0644)
			} else {
				errmsg += "路徑不存在!!!!!"
			}
		}
	} else {
		errmsg = "查無資料!!!!\n"
	}
	return errmsg
}
