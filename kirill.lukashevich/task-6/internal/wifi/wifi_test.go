package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	service "github.com/k1ryusha-13/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
)

var errInterfaces = errors.New("interfaces unavailable")

type wifiMock struct {
	interfaces []*wifi.Interface
	err        error
}

func (mock wifiMock) Interfaces() ([]*wifi.Interface, error) {
	return mock.interfaces, mock.err
}

func TestWiFiResults(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x01}
	second := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x02}
	cases := []struct {
		name          string
		interfaces    []*wifi.Interface
		wantAddresses []net.HardwareAddr
		wantNames     []string
	}{
		{
			name: "two interfaces",
			interfaces: []*wifi.Interface{
				{Name: "wlan0", HardwareAddr: first},
				{Name: "wlan1", HardwareAddr: second},
			},
			wantAddresses: []net.HardwareAddr{first, second},
			wantNames:     []string{"wlan0", "wlan1"},
		},
		{
			name:          "empty result",
			wantAddresses: []net.HardwareAddr{},
			wantNames:     []string{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := service.New(wifiMock{interfaces: tc.interfaces})

			addresses, err := client.GetAddresses()
			if err != nil || !reflect.DeepEqual(addresses, tc.wantAddresses) {
				t.Errorf("GetAddresses() = (%v, %v), want (%v, nil)", addresses, err, tc.wantAddresses)
			}

			names, err := client.GetNames()
			if err != nil || !reflect.DeepEqual(names, tc.wantNames) {
				t.Errorf("GetNames() = (%v, %v), want (%v, nil)", names, err, tc.wantNames)
			}
		})
	}
}

func TestWiFiInterfaceError(t *testing.T) {
	t.Parallel()

	client := service.New(wifiMock{err: errInterfaces})

	addresses, err := client.GetAddresses()
	if addresses != nil || !errors.Is(err, errInterfaces) {
		t.Errorf("GetAddresses() = (%v, %v), want (nil, wrapped %v)", addresses, err, errInterfaces)
	}

	names, err := client.GetNames()
	if names != nil || !errors.Is(err, errInterfaces) {
		t.Errorf("GetNames() = (%v, %v), want (nil, wrapped %v)", names, err, errInterfaces)
	}
}
