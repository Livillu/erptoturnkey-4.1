package e041

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	//"fmt"
	//"erptoturnkey-4.1/turnkey"
	"io/ioutil"
	//"strings"
)

func E0401(Mban, Tban common.BAN, InvoiceType common.InvoiceTypeEnum, YearMonth, InvoiceTrack, InvoiceBeginNo, InvoiceEndNo string, InvoiceBooklet int) string {
	errmsg := ""
	Mig := "E0401"
	Head1 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
	Head := "http://www.w3.org/2001/XMLSchema-instance"
	Head2 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
	var branchTrack = BranchTrack{}
	var main = Main{}
	var details = Details{}
	branchTrack.Head1 = Head1
	branchTrack.Head = Head
	branchTrack.Head2 = Head2

	main.HeadBan = Mban
	main.BranchBan = Tban
	main.InvoiceType = InvoiceType
	main.YearMonth = YearMonth
	main.InvoiceTrack = InvoiceTrack
	main.InvoiceBeginNo = InvoiceBeginNo
	main.InvoiceEndNo = InvoiceEndNo
	errmsg += main.Checked()
	if string(main.HeadBan) != "" && errmsg == "" {
		var branchTrackItem = BranchTrackItem{InvoiceBeginNo, InvoiceEndNo, InvoiceBooklet}
		errmsg += branchTrackItem.Checked()
		details.BranchTrackItem = append(details.BranchTrackItem, branchTrackItem)
		branchTrack.Main = main
		branchTrack.Details = details
		fsname := Mig + "-" + YearMonth + "-" + string(Mban) + ".xml"
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(branchTrack); err != nil {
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
