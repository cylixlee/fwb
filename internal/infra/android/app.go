package android

import (
	"context"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// App reads the package and launcher activity of a built apk.
func (t *toolchain) App(ctx context.Context, apkWindows string) (domain.AndroidApp, error) {
	sdk, err := t.Locate(ctx)
	if err != nil {
		return domain.AndroidApp{}, err
	}
	if sdk.AAPT == "" {
		return domain.AndroidApp{}, domain.NewError(consts.ErrorCodeAndroidNoAAPT)
	}
	out, err := t.run(ctx, sdk.AAPT, consts.AAPTDumpCommand, consts.AAPTBadgingCommand, apkWindows)
	if err != nil {
		return domain.AndroidApp{}, domain.WrapError(consts.ErrorCodeAndroidCommand, err, consts.AAPTBadgingCommand)
	}
	app, ok := parseBadging(out)
	if !ok {
		return domain.AndroidApp{}, domain.NewError(consts.ErrorCodeAndroidApp, apkWindows)
	}
	return app, nil
}
