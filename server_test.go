package zenrpc_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/semrush/zenrpc/v2"
	"github.com/semrush/zenrpc/v2/testdata"
)

var rpc = zenrpc.NewServer(zenrpc.Options{BatchMaxLen: 5, AllowCORS: true})

func init() {
	rpc.Register("arith", &testdata.ArithService{})
	rpc.Register("", &testdata.ArithService{})
	//rpc.Use(zenrpc.Logger(log.New(os.Stderr, "", log.LstdFlags)))
}

func TestServer_SMD(t *testing.T) {
	r := rpc.SMD()
	if b, err := json.Marshal(r); err != nil {
		t.Fatal(err)
	} else if !bytes.Contains(b, []byte("default")) {
		t.Error(string(b))
	}
}

func TestSMDParameterDefaults(t *testing.T) {
	arith := testdata.ArithService{}.SMD().Methods
	printer := testdata.PrintService{}.SMD().Methods
	phone := testdata.PhoneBook{}.SMD().Methods
	for _, tc := range []struct {
		got  *json.RawMessage
		want string
	}{
		{arith["Pow"].Parameters[1].Default, "2"},
		{arith["SumArray"].Parameters[0].Default, "[1,2,4]"},
		{phone["Get"].Parameters[1].Default, "0"},
		{phone["Save"].Parameters[1].Default, "false"},
		{printer["PrintRequiredDefault"].Parameters[0].Default, `"test"`},
		{printer["PrintOptionalWithDefault"].Parameters[0].Default, `"test"`},
	} {
		if tc.got == nil || string(*tc.got) != tc.want {
			t.Errorf("got default %v, want %s", tc.got, tc.want)
		}
	}
	if printer["PrintOptional"].Parameters[0].Default != nil {
		t.Error("optional parameter without a default should omit it")
	}
}
