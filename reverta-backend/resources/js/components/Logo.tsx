import onDark from '../assets/reverta-logo-on-dark.svg';
import logo from '../assets/reverta-logo.svg';

// The primary logo on light grounds, the on-dark version in dark mode.
export function Logo({ className }: { className: string }) {
    return (
        <picture>
            <source srcSet={onDark} media="(prefers-color-scheme: dark)" />
            <img src={logo} alt="Reverta" className={className} />
        </picture>
    );
}
