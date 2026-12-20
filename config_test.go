package wifiqr

import (
	"testing"
)

func TestNewEncryptionProtocol(t *testing.T) {
	type args struct {
		t string
	}
	tests := []struct {
		name    string
		args    args
		want    EncryptionProtocol
		wantErr bool
	}{
		{
			name: wpaStr,
			args: args{
				t: wpaStr,
			},
			want:    WPA,
			wantErr: false,
		},
		{
			name: wpa2Str,
			args: args{
				t: wpa2Str,
			},
			want:    WPA2,
			wantErr: false,
		},
		{
			name: wepStr,
			args: args{
				t: wepStr,
			},
			want:    WEP,
			wantErr: false,
		},
		{
			name: noneStr,
			args: args{
				t: noneStr,
			},
			want:    NONE,
			wantErr: false,
		},
		{
			name: "WPA3",
			args: args{
				t: "wpa3",
			},
			want:    WPA3,
			wantErr: false,
		},
		{
			name: "error",
			args: args{
				t: "invalid",
			},
			want:    WPA2,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewEncryptionProtocol(tt.args.t)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewEncryptionProtocol() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("NewEncryptionProtocol() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEncryptionProtocol_String(t *testing.T) {
	tests := []struct {
		name string
		ep   EncryptionProtocol
		want string
	}{
		{
			name: wpaStr,
			ep:   WPA,
			want: "WPA",
		},
		{
			name: wpa2Str,
			ep:   WPA2,
			want: "WPA2",
		},
		{
			name: wepStr,
			ep:   WEP,
			want: "WEP",
		},
		{
			name: noneStr,
			ep:   NONE,
			want: "NONE",
		},
		{
			name: wpa3Str,
			ep:   WPA3,
			want: "WPA3",
		},
		{
			name: noneStr,
			ep:   99,
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ep.String(); got != tt.want {
				t.Errorf("EncryptionProtocol.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEncryptionProtocol_Code(t *testing.T) {
	tests := []struct {
		name string
		ep   EncryptionProtocol
		want string
	}{
		{
			name: wpaStr,
			ep:   WPA,
			want: "WPA",
		},
		{
			name: wpa2Str,
			ep:   WPA2,
			want: wpaStr,
		},
		{
			name: wepStr,
			ep:   WEP,
			want: "WEP",
		},
		{
			name: noneStr,
			ep:   NONE,
			want: "nopass",
		},
		{
			name: noneStr,
			ep:   99,
			want: "",
		}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ep.Code(); got != tt.want {
				t.Errorf("EncryptionProtocol.Code() = %v, want %v", got, tt.want)
			}
		})
	}
}
