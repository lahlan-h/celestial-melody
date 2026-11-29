interface LandingIconProps {
  src: string;
  alt: string;
  size?: number;
}

const LandingIcon = ({ src, alt, size }: LandingIconProps) => {
  return (
    <div style={{ display: "grid", placeItems: "center" }}>
      <img src={src} alt={alt} width={size} height={size} />
    </div>
  );
};

export default LandingIcon;
