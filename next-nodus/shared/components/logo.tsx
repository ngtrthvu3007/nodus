type NodusLogoProps = {
  className?: string;
};

export const NodusLogo = ({ className = "size-7" }: NodusLogoProps) => (
  <div className="text-center ">
    <svg viewBox="0 0 32 32" role="img" aria-label="Nodus" className={className}>
      {/* Same shape as app/icon.svg, in theme colors so it follows dark mode. */}
      <path d="M8.5 3H19L26 10V26.5Q26 29 23.5 29H8.5Q6 29 6 26.5V5.5Q6 3 8.5 3Z" className="fill-primary" />
      <path d="M19 3V8Q19 10 21 10H26Z" className="fill-primary opacity-50" />
      <path
        d="M14.1 13.5H11.6V23.5H14.1M20.3 13.5H17.8V23.5H20.3"
        className="stroke-on-primary"
        fill="none"
        strokeWidth="2.2"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  </div>
);
