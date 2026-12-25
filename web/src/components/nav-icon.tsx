// The small drawings beside the sections in the sidebar. The name beside each says the same.
const drawings: Record<string, string> = {
  Dashboard: "M2.500 7 8 2.500 13.500 7v6.500h-4v-4h-3v4h-4z",
  Sites: "M14 8A6 6 0 1 1 2 8a6 6 0 0 1 12 0ZM2 8h12M8 2c4 3.500 4 8.500 0 12M8 2c-4 3.500-4 8.500 0 12",
  Protection: "M8 1.800 13.200 3.600v3.900c0 3.200-2.100 5.500-5.200 6.700-3.100-1.200-5.200-3.500-5.200-6.700V3.600z",
  Certificates: "M12 6A4 4 0 1 1 4 6a4 4 0 0 1 8 0ZM5.700 9.500 4.800 14 8 12.300l3.200 1.700-.9-4.500",
  Operations: "M2 5h11M10.500 2.500 13 5l-2.500 2.500M14 11H3M5.500 8.500 3 11l2.500 2.500",
  Administration:
    "M2 4.500h6M12 4.500h2M2 11.500h2M8 11.500h6M12 4.500a2 2 0 1 1-4 0 2 2 0 0 1 4 0ZM8 11.500a2 2 0 1 1-4 0 2 2 0 0 1 4 0Z",
};
// The quick view has pages where the other one has sections.
const same: Record<string, string> = { Attacks: "Protection", System: "Administration" };

export const NavIcon = ({ name }: { name: string }) => (
  <svg
    viewBox="0 0 16 16"
    className="size-4 flex-none"
    fill="none"
    stroke="currentColor"
    strokeWidth="1.500"
    strokeLinecap="round"
    strokeLinejoin="round"
    aria-hidden="true"
  >
    <path d={drawings[same[name] ?? name]} />
  </svg>
);
