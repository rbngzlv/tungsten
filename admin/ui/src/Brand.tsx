// BrandMark is the app's logo (Config.Logo, and LogoDark in the dark theme),
// or, without one, a tile with the brand's first letter.

const root = document.getElementById('admin');
const logo = root?.dataset.logo;
const logoDark = root?.dataset.logoDark;

export function BrandMark({ brand, size = 'size-7', logoSize = 'h-7 max-w-36' }: { brand: string; size?: string; logoSize?: string }) {
    if (logo) {
        // The name sits beside the mark, so the image itself is decorative.
        return (
            <span className={`flex ${logoSize} shrink-0 items-center`}>
                <img src={logo} alt="" className={`h-full w-auto max-w-full object-contain ${logoDark ? 'brand-logo-light' : ''}`} />
                {logoDark && <img src={logoDark} alt="" className="brand-logo-dark h-full w-auto max-w-full object-contain" />}
            </span>
        );
    }
    return (
        <span className={`grid ${size} shrink-0 place-items-center rounded-lg bg-ink text-[13px] font-semibold text-canvas shadow-lift`}>
            {brand.charAt(0).toUpperCase()}
        </span>
    );
}
