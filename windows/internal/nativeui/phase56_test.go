package nativeui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestNativeUIPhase6TipCreatorSheet(t *testing.T) {
	fb := &fakeBackend{}
	app := New(fb)
	var openedURI string
	app.openExternal = func(u string) error {
		openedURI = u
		return nil
	}

	tt := ui.NewTester(app.View, 1280, 820)
	app.openToolsModal(toolsTabPlugins)
	app.Refresh()
	tt.Frame()
	for _, label := range []string{"启用打赏创作者", "打赏创作者", "打开打赏面板"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	if err := tt.Focus(app.t("dialog.tip.recipientLabel")); err != nil {
		t.Fatal(err)
	}
	tt.Type("planetable.eth")
	preview := func(value string) {
		t.Helper()
		if !tt.HasExactText("EIP-681: ethereum:planetable.eth@1?value=" + value) {
			t.Errorf("expected payment preview for %s wei", value)
		}
	}
	preview("5000000000000000")
	if err := tt.Focus(app.t("dialog.tip.amountLabel")); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("0.012")
	preview("12000000000000000")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("invalid")
	if tt.HasText("EIP-681:") {
		t.Error("invalid amount retained an old URI")
	}
	if err := tt.Click(app.t("dialog.tip.primary")); err != nil {
		t.Fatal(err)
	}
	if app.tipErr == "" || openedURI != "" || !tt.HasText(app.tipErr) {
		t.Fatal("invalid amount should report an error without opening the wallet")
	}
	invalid := app.tipErr
	if err := tt.Click("0.01 ETH"); err != nil {
		t.Fatalf("expected 0.01 ETH preset button: %v", err)
	}
	tt.Frame()
	preview("10000000000000000")
	if tt.HasText(invalid) {
		t.Fatal("corrected payment still reports the old validation error")
	}
	if err := tt.Click("在钱包中打开支付链接"); err != nil {
		t.Fatalf("expected primary tip button: %v", err)
	}
	tt.Frame()
	if openedURI != "ethereum:planetable.eth@1?value=10000000000000000" {
		t.Fatalf("unexpected tip URI: %q", openedURI)
	}
	if app.tipModalOpen {
		t.Fatal("expected tip sheet to close after opening wallet link")
	}
}
