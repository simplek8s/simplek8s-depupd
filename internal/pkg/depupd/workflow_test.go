package depupd

import (
	"bytes"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
)

var testKeyringWithGnuDummy []byte = []byte(`-----BEGIN PGP PRIVATE KEY BLOCK-----

lDsEZh+WbRYJKwYBBAHaRw8BAQdAEjnR34RVv1frfEuoYHqiZmFq+F/9EEQNVtFL
fyCp68X/AGUAR05VAbQiVGVzdGluZyAoVGVzdGluZykgPHRlc3RAbG9jYWxob3N0
PoiZBBMWCgBBFiEEc/rPGVeWYp+4RRqNamWM/m6zGiUFAmYflm0CGwMFCZhBS4AF
CwkIBwICIgIGFQoJCAsCBBYCAwECHgcCF4AACgkQamWM/m6zGiV86gD/YHGrv4C2
t0S+ybt49VBPNf/N2RYMBmjLQOznPaly/vMA/RZVLsACsgPaUBzlEsTF8eYaakjr
AUN1Iy8CLgyJx/MEnIYEZh/CHBYJKwYBBAHaRw8BAQdAfumho9+yGI9MAFR587Ym
b1+/SeWvJ37fwONtpP2FBZT+BwMCwQwOd1obKbX/GZAcJ78YNK4cBLhfi+xOlhNt
mT1Pl8ry1v7qGKUjJ2pS1gN0p1Yt8ePTuoJlCMuQW8eEIkHb8C83Dp1Aehm9SMcY
3OVvV4j1BBgWCgAmFiEEc/rPGVeWYp+4RRqNamWM/m6zGiUFAmYfwhwCGwIFCZhB
S4AAgQkQamWM/m6zGiV2IAQZFgoAHRYhBPj6pHm1gzKPacdnhSJPswBDlQYgBQJm
H8IcAAoJECJPswBDlQYgRpABANMyWYQ34ODoPfOS0gbhsEcIiZ7shIcYZEhnRwCE
Cn+8AQDBan2+Er3del66jjKcl/kZ1wUgw2PmIeUd6J/hQRobCaD8AQCnlY65p35r
ARVm1kIWyYUaGgDdUcZMVp8Ebm8s4iNjUgD/RYTV//UyTBYPOPC7W7sK8Pb635Op
bZAGt8Lyy5Sn8g4=
=blA4
-----END PGP PRIVATE KEY BLOCK-----
`)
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
