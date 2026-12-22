/** The small mark that says there is more behind a word or a choice. It takes the colour of its text. */
const Chevron = ({ className }: { className?: string }) => (
  <svg className={className} viewBox="0 0 12 12" fill="none" aria-hidden="true">
    <path d="M2 4l4 4 4-4" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" />
  </svg>
);

export default Chevron;
