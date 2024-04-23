package bot

import (
	"bytes"
	_ "embed"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
)

//go:embed test/keyring_with_gnu_dummy.asc
var testKeyringWithGnuDummy []byte
var testKeyringWithGnuDummyKeyId = "224FB30043950620" // Subkey KeyId, fetch from `gpg --list-packets internal/pkg/bot/test/keyring_with_gnu_dummy.asc`.

func Test_findEntityByKeyId(t *testing.T) {
	el, err := openpgp.ReadArmoredKeyRing(bytes.NewBuffer(testKeyringWithGnuDummy))
	if err != nil {
		t.Fatal(err)
	}

	type args struct {
		entityList openpgp.EntityList
		keyId      string
	}
	tests := []struct {
		name string
		args args
		want []byte
	}{
		{
			name: "with-gnu-dummy",
			args: args{
				entityList: el,
				keyId:      testKeyringWithGnuDummyKeyId,
			},
			want: []byte("73FACF195796629FB8451A8D6A658CFE6EB31A25"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findEntityByKeyId(tt.args.entityList, tt.args.keyId); bytes.Equal(got.PrimaryKey.Fingerprint, tt.want) {
				t.Errorf("findEntityByKeyId() = %v, want %v", got, tt.want)
			}
		})
	}
}
