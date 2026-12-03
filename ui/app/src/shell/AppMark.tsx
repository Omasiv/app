/**
 * The app mark at its small size: the `Logo.svg` geometry (brand/svg/mark/mark-small-*), with a
 * 12-unit outline so the three lines hold up below 40 px. Fills follow the theme: ring `--text`,
 * grey lines `--muted`, accent line `--accent`. Use the full mark from the brand pack at 40 px and above.
 */
export function AppMark({ size = 20 }: { size?: number }) {
  return (
    <svg
      className="pr-app-mark"
      width={size}
      height={(size * 451) / 526}
      viewBox="0 0 526 451"
      aria-hidden="true"
      focusable="false"
    >
      <g transform="matrix(0.504798,0,0,0.504798,0,17.27)">
        <g transform="matrix(1,0,0,1,-275,-636)">
          <g transform="matrix(0.853068,0,0,0.853068,40.406363,214.584522)">
            <path
              d="M701.326,1460.034L701.278,1460.432C457.934,1430.75 275,1224.148 275,979C275,711.321 492.321,494 760,494C1005.148,494 1211.75,676.934 1241.432,920.278L1240.76,920.36C1240.772,920.823 1240.778,921.287 1240.778,921.753C1240.778,950.961 1217.066,974.673 1187.858,974.673C1162.551,974.673 1141.37,956.871 1136.163,933.118L1135.831,933.158C1112.66,743.191 951.375,600.383 760,600.383C551.036,600.383 381.383,770.036 381.383,979C381.383,1170.375 524.191,1331.66 714.158,1354.831L714.125,1355.104C738.99,1359.434 757.92,1381.143 757.92,1407.239C757.92,1436.447 734.207,1460.16 704.999,1460.16C703.765,1460.16 702.54,1460.117 701.326,1460.034Z"
              fill="var(--text)"
              stroke="var(--text)"
              strokeWidth="12"
              strokeLinejoin="round"
            />
          </g>
          <g transform="matrix(0.935917,0,0,1.377778,-31.633865,-171.855708)">
            <path
              d="M1440,1035C1440,1059.836 1410.317,1080 1373.755,1080L835.245,1080C798.683,1080 769,1059.836 769,1035C769,1010.164 798.683,990 835.245,990L1373.755,990C1410.317,990 1440,1010.164 1440,1035Z"
              fill="var(--accent)"
              stroke="var(--accent)"
              strokeWidth="12"
              strokeLinejoin="round"
            />
          </g>
          <g transform="matrix(0.678092,0,0,1.377778,169.251942,-33.59885)">
            <path
              d="M1440,1035C1440,1059.836 1399.03,1080 1348.567,1080L860.433,1080C809.97,1080 769,1059.836 769,1035C769,1010.164 809.97,990 860.433,990L1348.567,990C1399.03,990 1440,1010.164 1440,1035Z"
              fill="var(--muted)"
              stroke="var(--muted)"
              strokeWidth="12"
              strokeLinejoin="round"
            />
          </g>
          <g transform="matrix(0.803279,0,0,1.377778,72.676992,-310.529531)">
            <path
              d="M1440,1035C1440,1059.836 1405.415,1080 1362.816,1080L846.184,1080C803.585,1080 769,1059.836 769,1035C769,1010.164 803.585,990 846.184,990L1362.816,990C1405.415,990 1440,1010.164 1440,1035Z"
              fill="var(--muted)"
              stroke="var(--muted)"
              strokeWidth="12"
              strokeLinejoin="round"
            />
          </g>
        </g>
      </g>
    </svg>
  );
}
