import { useEffect, useState, type CSSProperties, type ReactNode } from 'react';

// The isometric school on the way in. Everything is drawn from world
// coordinates (x runs down-right, y runs down-left, z is up), so a
// building is a box and a window is a rect on one of its walls.
// Later things are nearer: the order in the file is the depth order.

const C = 0.866;
const iso = (x: number, y: number, z = 0) => [500 + (x - y) * C, 560 + (x + y) * 0.5 - z] as const;
const poly = (...pts: [number, number, number?][]) => pts.map((p) => iso(...p).map((n) => n.toFixed(1)).join()).join(' ');

type P = { x: number; y: number; z?: number; children: ReactNode };
/** Three drawing planes: the ground, a wall facing the road, a wall facing the court. */
const Flat = ({ x, y, z, children }: P) => <g transform={`matrix(${C} .5 -${C} .5 ${iso(x, y, z).join(' ')})`}>{children}</g>;
const Front = ({ x, y, z, children }: P) => <g transform={`matrix(${C} .5 0 1 ${iso(x, y, z).join(' ')})`}>{children}</g>;
const Side = ({ x, y, z, children }: P) => <g transform={`matrix(${C} -.5 0 1 ${iso(x, y, z).join(' ')})`}>{children}</g>;

type BoxProps = { x: number; y: number; z?: number; w: number; d: number; h: number; m: string; roof?: string };
/** `m` is the material; `roof` sinks a roof behind a low parapet. */
function Box({ x, y, z = 0, w, d, h, m, roof }: BoxProps) {
  const t = z + h, a = x + 6, b = y + 6, e = x + w - 6, f = y + d - 6, p = 9;
  return (
    <g className={`m-${m}`}>
      <polygon className="top" points={poly([x, y, t], [x + w, y, t], [x + w, y + d, t], [x, y + d, t])} />
      <polygon className="front" points={poly([x, y + d, t], [x + w, y + d, t], [x + w, y + d, z], [x, y + d, z])} />
      <polygon className="side" points={poly([x + w, y + d, t], [x + w, y, t], [x + w, y, z], [x + w, y + d, z])} />
      {roof ? (
        <>
          <polygon className="front" points={poly([a, b, t], [e, b, t], [e, b + p, t], [a + p, b + p, t])} />
          <polygon className="side" points={poly([a, b, t], [a + p, b + p, t], [a + p, f, t], [a, f, t])} />
          <polygon className={`m-${roof} top`} points={poly([a + p, b + p, t], [e, b + p, t], [e, f, t], [a + p, f, t])} />
        </>
      ) : null}
    </g>
  );
}

/** Light comes from the left, so shadows fall to the right. */
const Shadow = ({ x, y, w, d, h }: { x: number; y: number; w: number; d: number; h: number }) => {
  const a = h * 0.5, b = h * 0.16;
  return <polygon className="shade" points={poly([x, y + d], [x + w, y + d], [x + w + a, y + d - b], [x + w + a, y - b], [x + a, y - b], [x, y])} />;
};

function Tree({ x, y, s = 1, sway }: { x: number; y: number; s?: number; sway?: number }) {
  const [cx, cy] = iso(x, y);
  return (
    <g transform={`translate(${cx} ${cy}) scale(${s})`}>
      <ellipse className="shade" cx="20" cy="-1" rx="36" ry="14" />
      <path className="trunk" d="M-4 0 L-2.5 -42 H2.5 L4 0 Z" />
      <g className="leaves" style={sway === undefined ? undefined : { animationDelay: `${-sway}s` }} data-sway={sway === undefined ? undefined : ''}>
        <ellipse className="leaf-dark" cx="15" cy="-49" rx="21" ry="18" />
        <ellipse className="leaf-dark" cx="0" cy="-64" rx="31" ry="27" />
        <ellipse className="leaf" cx="-4" cy="-69" rx="26" ry="21" />
        <ellipse className="leaf-light" cx="-10" cy="-77" rx="13" ry="8" />
      </g>
    </g>
  );
}

function Lamp({ x, y }: { x: number; y: number }) {
  const [cx, cy] = iso(x, y);
  return (
    <g transform={`translate(${cx} ${cy})`}>
      <ellipse className="glow" cx="0" cy="0" rx="58" ry="32" />
      <path className="pole" d="M0 0 V-74 H12" />
      <rect className="bulb" x="7" y="-75" width="14" height="6" rx="3" />
    </g>
  );
}

function Car({ x, y, m }: { x: number; y: number; m: string }) {
  return (
    <>
      <polygon className="shade" points={poly([x, y + 30], [x + 70, y + 30], [x + 80, y + 26], [x + 80, y - 2], [x + 10, y - 2])} />
      <Box x={x} y={y} z={5} w={66} d={30} h={14} m={m} />
      <Box x={x + 14} y={y + 2} z={19} w={36} d={26} h={13} m="glass" />
      <Flat x={x + 14} y={y + 2} z={32}><rect className={`m-${m} top`} width="36" height="26" /></Flat>
      <Front x={x} y={y + 30} z={6}><circle className="tyre" cx="14" cy="0" r="7" /><circle className="tyre" cx="52" cy="0" r="7" /></Front>
      <Side x={x + 66} y={y + 30} z={15}><rect className="bulb" x="2" width="6" height="4" /><rect className="bulb" x="22" width="6" height="4" /></Side>
    </>
  );
}

function Bus() {
  const x = 0, y = 222;
  return (
    <>
      <polygon className="shade" points={poly([x, y + 38], [x + 130, y + 38], [x + 152, y + 30], [x + 152, y - 6], [x + 20, y - 6])} />
      <Box x={x} y={y} z={7} w={126} d={38} h={48} m="sun" />
      <Front x={x} y={y + 38} z={55}>
        {[8, 31, 54, 77, 100].map((u) => <rect key={u} className="pane" x={u} y="8" width="19" height="15" rx="2" />)}
        <rect className="ink" y="29" width="126" height="3" />
        <text className="sign ink" x="63" y="42" fontSize="8">SCHOOL BUS</text>
        <circle className="tyre" cx="26" cy="49" r="9" /><circle className="tyre" cx="100" cy="49" r="9" />
      </Front>
      <Side x={x + 126} y={y + 38} z={55}>
        <rect className="pane" x="4" y="7" width="30" height="19" rx="2" />
        <rect className="bulb" x="4" y="36" width="7" height="5" /><rect className="bulb" x="27" y="36" width="7" height="5" />
      </Side>
    </>
  );
}

function Kid({ m, delay }: { m: string; delay: number }) {
  const [cx, cy] = iso(-55, 172);
  return (
    <g transform={`translate(${cx} ${cy})`}>
      <g className="kid" style={{ animationDelay: `${-delay}s`, '--at': (delay + 1) / 14 } as CSSProperties}>
        <ellipse className="shade" cx="4" cy="0" rx="9" ry="4" />
        <g className="kid-hop">
          <path className="legs" d="M-3 -1 V-9 M3 -1 V-9" />
          <rect className={`m-${m} top`} x="-6" y="-24" width="12" height="17" rx="5" />
          <rect className="m-sun front" x="-9" y="-22" width="7" height="11" rx="3" />
          <circle className="skin" cx="0" cy="-29" r="5.5" />
          <path className="ink" d="M-5.5 -29 a5.5 5.5 0 0 1 11 0 Z" />
        </g>
      </g>
    </g>
  );
}

function Hoop({ x, y, flip }: { x: number; y: number; flip?: boolean }) {
  return (
    <Front x={x} y={y} z={0}>
      <path className="pole" d="M0 0 V-52" />
      <rect className="board" x="-17" y="-76" width="34" height="25" rx="2" />
      <rect className="board-line" x="-6" y="-66" width="12" height="9" />
      {flip ? null : <ellipse className="rim" cx="0" cy="-52" rx="8" ry="3" />}
    </Front>
  );
}

/** Every classroom window: which wall it is on, and where. */
type Pane = [wall: 'side' | 'front' | 'wing' | 'end', u: number, v: number];
const grid = (wall: Pane[0], from: number, cols: number, step: number): Pane[] =>
  Array.from({ length: cols * 3 }, (_, i) => [wall, from + (i % cols) * step, 18 + Math.floor(i / cols) * 39]);
const PANES = [...grid('front', 196, 5, 32), ...grid('side', 14, 3, 34), ...grid('wing', 14, 5, 29), ...grid('end', 12, 3, 31)];
// 29 shares no factor with the count, so the lights scatter instead of sweeping.
const RANK = PANES.map((_, i) => (i * 29) % PANES.length);

function Panes({ wall, lit }: { wall: Pane[0]; lit: number }) {
  return <>{PANES.map(([w, u, v], i) => w === wall ? <rect key={i} className="pane" data-on={RANK[i]! < lit ? '' : undefined} x={u} y={v} width="19" height="25" rx="2" /> : null)}</>;
}

/** The light follows the hour outside. */
function skyAt(hour: number): 'day' | 'dusk' | 'night' {
  if (hour >= 7 && hour < 17) return 'day';
  return hour === 6 || hour === 17 || hour === 18 ? 'dusk' : 'night';
}

export function Campus({ lit, open }: { lit: number; open: boolean }) {
  const [now, setNow] = useState(() => new Date());
  const [still, setStill] = useState(false);
  // The second hand is a CSS turn; it only needs to know where to start.
  const [second] = useState(() => now.getSeconds() + now.getMilliseconds() / 1000);
  useEffect(() => {
    const t = setInterval(() => setNow(new Date()), 1000);
    return () => clearInterval(t);
  }, []);
  const minute = now.getMinutes();
  const sky = skyAt(now.getHours());
  const lights = { day: 4, dusk: 16, night: 26 }[sky] + lit * 2;
  return (
    <>
      <svg className="town" viewBox="0 0 1000 1040" preserveAspectRatio="xMidYMin slice" aria-hidden="true" data-sky={sky} data-open={open || undefined} data-still={still || undefined}>
        {/* Ground */}
        <rect className="m-lawn top" width="1000" height="1040" />
        <Flat x={-430} y={-500}>
          <rect className="m-track top" width="400" height="230" rx="115" />
          <rect className="track-line" x="12" y="12" width="376" height="206" rx="103" />
          <rect className="track-line" x="24" y="24" width="352" height="182" rx="91" />
          <rect className="m-pitch top" x="36" y="36" width="328" height="158" rx="79" />
          <rect className="chalk" x="92" y="52" width="216" height="126" /><path className="chalk" d="M200 52 V178" /><circle className="chalk" cx="200" cy="115" r="24" />
        </Flat>
        <Flat x={-172} y={-22}><rect className="m-path top" width="376" height="66" /><rect className="m-path top" x="77" width="80" height="220" /></Flat>
        <Flat x={220} y={-112}>
          <rect className="m-court top" width="186" height="236" rx="4" />
          <rect className="chalk" x="10" y="10" width="166" height="216" /><path className="chalk" d="M10 118 H176" /><circle className="chalk" cx="93" cy="118" r="24" />
          <path className="chalk" d="M66 10 V58 H120 V10 M66 226 V178 H120 V226" />
        </Flat>
        <Flat x={-1000} y={192}><rect className="m-path top" width="2200" height="150" /><rect className="m-road top" y="24" width="2200" height="102" /></Flat>
        <Flat x={428} y={-900}><rect className="m-path top" width="138" height="2100" /><rect className="m-road top" x="22" width="94" height="2100" /></Flat>
        <Flat x={-1000} y={216}><rect className="m-road top" x="1420" width="150" height="102" /></Flat>
        <path className="lane" d={`M${iso(-900, 267).join(' ')} L${iso(405, 267).join(' ')} M${iso(497, 180).join(' ')} L${iso(497, -400).join(' ')} M${iso(497, 350).join(' ')} L${iso(497, 900).join(' ')}`} />
        <Flat x={412} y={222}>{[0, 16, 32, 48, 64, 80].map((v) => <rect key={v} className="zebra" y={v} width="28" height="9" />)}</Flat>

        {/* Behind the school */}
        <Tree x={-560} y={-330} /><Tree x={-500} y={-260} s={1.15} sway={1} /><Tree x={-20} y={-420} s={1.1} /><Tree x={20} y={-330} sway={3} /><Tree x={60} y={-250} s={0.9} />
        <Tree x={-430} y={-190} /><Tree x={-360} y={-200} s={0.85} /><Tree x={170} y={-300} s={1.1} /><Tree x={230} y={-210} s={0.95} sway={2} />

        {/* Hostel */}
        <Shadow x={-490} y={-50} w={124} d={130} h={190} />
        <Box x={-490} y={-50} w={124} d={130} h={190} m="sky" roof="cream" />
        <Box x={-466} y={-20} z={181} w={34} d={34} h={24} m="cream" />
        <Front x={-490} y={80} z={190}>
          {[0, 1, 2, 3].flatMap((r) => [14, 52, 90].map((u) => <rect key={`${r}${u}`} className="pane" data-on={(r * 3 + u) % 4 === 0 || (sky !== 'day' && (r + u) % 3 !== 0) ? '' : undefined} x={u} y={22 + r * 41} width="20" height="25" rx="2" />))}
        </Front>
        <Side x={-366} y={80} z={190}>
          <text className="sign m-cream top" x="65" y="17" fontSize="13">HOSTEL</text>
          {[0, 1, 2, 3].flatMap((r) => [14, 55, 96].map((u) => r === 3 && u === 55 ? <rect key="door" className="ink" x="53" y="142" width="26" height="48" /> : <rect key={`${r}${u}`} className="pane" data-on={(r * 5 + u) % 3 === 0 || (sky === 'night' && u !== 55) ? '' : undefined} x={u} y={24 + r * 41} width="20" height="25" rx="2" />))}
        </Side>

        {/* School */}
        <Shadow x={-290} y={-150} w={470} d={120} h={140} />
        <Shadow x={-290} y={-30} w={110} d={165} h={140} />
        <Box x={-290} y={-150} w={470} d={120} h={140} m="brick" roof="cream" />
        <Front x={-180} y={-30} z={140}>{[18, 57, 96].flatMap((v) => [12, 42].map((u) => <rect key={`${u}${v}`} className="pane" data-on={(u + v + lit) % 4 === 0 ? '' : undefined} x={u} y={v} width="19" height="25" rx="2" />))}</Front>
        <Front x={-180} y={-30} z={140}><Panes wall="front" lit={lights} /><rect className="plinth" x="0" y="133" width="360" height="7" /></Front>
        <Side x={180} y={-30} z={140}><Panes wall="side" lit={lights} /><rect className="plinth" y="133" width="120" height="7" /></Side>
        {/* Solar panels and a water tank */}
        {[20, 70, 120].map((x) => <Flat key={x} x={x} y={-122} z={140}><rect className="solar" width="40" height="66" /><path className="solar-line" d="M20 0 V66 M0 22 H40 M0 44 H40" /></Flat>)}
        <Box x={-262} y={-128} z={134} w={44} d={44} h={26} m="sky" />
        <Box x={-290} y={-30} w={110} d={165} h={140} m="brick" roof="cream" />
        <Front x={-290} y={135} z={140}><Panes wall="end" lit={lights} /><rect className="plinth" y="133" width="110" height="7" /></Front>
        <Side x={-180} y={135} z={140}><Panes wall="wing" lit={lights} /><rect className="plinth" y="133" width="165" height="7" /></Side>
        <Tree x={-140} y={50} s={0.62} /><Tree x={-140} y={110} s={0.68} sway={2.4} />

        {/* Clock tower: the way in */}
        <Box x={-110} y={-30} w={110} d={32} h={140} m="cream" />
        <Box x={-110} y={-108} z={140} w={110} d={110} h={118} m="cream" />
        <Box x={-118} y={-116} z={252} w={126} d={126} h={10} m="brick" />
        <g className="m-roof">
          <polygon className="front" points={poly([-118, 10, 262], [8, 10, 262], [-55, -53, 350])} />
          <polygon className="side" points={poly([8, 10, 262], [8, -116, 262], [-55, -53, 350])} />
        </g>
        <g transform={`translate(${iso(-55, -53, 348).join(' ')})`}>
          <path className="pole" d="M0 0 V-62" />
          <path className="flag" d="M1 -62 C14 -70 26 -54 44 -62 V-36 C26 -28 14 -44 1 -36 Z" />
        </g>
        <Side x={0} y={2} z={258}>{[20, 50, 80].map((u) => <rect key={u} className="pane" data-on="" x={u - 4} y="38" width="17" height="46" rx="8.5" />)}</Side>
        <Front x={-55} y={2} z={200}>
          <circle className="dial" r="40" />
          {Array.from({ length: 12 }, (_, i) => <path key={i} className="tick" d={i % 3 ? 'M0 -32 V-30' : 'M0 -32 V-27'} transform={`rotate(${i * 30})`} />)}
          <path className="hand hand-hour" d="M0 3 V-19" transform={`rotate(${(now.getHours() % 12) * 30 + minute / 2})`} />
          <path className="hand" d="M0 4 V-28" transform={`rotate(${minute * 6})`} />
          <path className="second" d="M0 7 V-30" style={{ animationDelay: `${-second}s` }} /><circle className="ink" r="3" />
        </Front>
        <Front x={-55} y={2} z={0}>
          <path className="doorway" d="M-29 0 V-60 a29 29 0 0 1 58 0 V0 Z" />
          <path className="door door-left" d="M-29 0 V-60 a29 29 0 0 1 29 -29 V0 Z" /><path className="door door-right" d="M29 0 V-60 a29 29 0 0 0 -29 -29 V0 Z" />
          <text className="sign ink" y="-108" fontSize="14">EDUCONNECT</text>
        </Front>

        {/* Yard and court */}
        <Kid m="sky" delay={0} /><Kid m="brick" delay={4.6} /><Kid m="roof" delay={9.4} />
        <Hoop x={313} y={-106} />
        <g transform={`translate(${iso(330, 20).join(' ')})`}><ellipse className="shade ball-shade" rx="8" ry="4" /><circle className="ball" cy="-7" r="7" /></g>
        <Hoop x={313} y={118} flip />
        <Tree x={60} y={110} s={0.8} sway={0.6} /><Tree x={130} y={90} s={0.9} /><Tree x={180} y={140} s={0.75} sway={3.4} />
        <Tree x={-430} y={130} s={0.95} sway={1.7} /><Tree x={-350} y={140} s={0.8} />
        <Box x={-600} y={178} w={478} d={10} h={16} m="hedge" /><Box x={12} y={178} w={404} d={10} h={16} m="hedge" />
        <Box x={-118} y={176} w={12} d={14} h={44} m="brick" /><Box x={0} y={176} w={12} d={14} h={44} m="brick" />
        <Lamp x={-260} y={204} /><Lamp x={150} y={204} />

        {/* Traffic */}
        <Car x={468} y={-20} m="brick" />
        <g className="drive drive-bus"><Bus /></g>
        <g className="drive drive-one"><Car x={0} y={278} m="sky" /></g>
        <g className="drive drive-two"><Car x={0} y={278} m="cream" /></g>

        {/* Across the road */}
        <Tree x={620} y={60} s={1.1} sway={2.1} /><Tree x={600} y={150} s={0.9} /><Tree x={620} y={390} s={1.2} sway={0.3} />
        <Lamp x={330} y={330} />
        <Tree x={-60} y={400} s={1.05} sway={1.2} /><Tree x={20} y={420} s={0.8} />
        <Shadow x={90} y={372} w={150} d={120} h={96} />
        <Box x={90} y={372} w={150} d={120} h={96} m="cream" roof="roof" />
        <Box x={112} y={400} z={87} w={34} d={30} h={20} m="cream" />
        <Front x={90} y={492} z={96}><rect className="pane" data-on="" x="12" y="46" width="78" height="38" /><rect className="ink" x="104" y="44" width="28" height="52" /></Front>
        <Side x={240} y={492} z={96}>
          <text className="sign ink" x="60" y="22" fontSize="15">BOOKS</text>
          <rect className="pane" data-on="" x="12" y="50" width="96" height="34" />
        </Side>
        {Array.from({ length: 8 }, (_, i) => <polygon key={i} className={`${i % 2 ? 'm-cream' : 'm-brick'} side`} points={poly([240, 492 - i * 15, 66], [240, 477 - i * 15, 66], [264, 477 - i * 15, 50], [264, 492 - i * 15, 50])} />)}
        <Tree x={310} y={430} s={1} sway={2.8} /><Tree x={380} y={480} s={1.15} />

        {/* Birds */}
        <g className="birds"><path d="M0 0 q6 -7 11 0 q6 -7 11 0" /><path d="M30 16 q5 -6 9 0 q5 -6 9 0" /><path d="M-22 20 q5 -6 9 0 q5 -6 9 0" /></g>
      </svg>
      <p className="town-now">
        <time dateTime={now.toISOString()}>{now.toLocaleDateString('en-IN', { weekday: 'long' })}, {now.toLocaleTimeString('en-IN', { hour: 'numeric', minute: '2-digit' })}</time>
        <button type="button" className="text-btn" aria-label={still ? 'Play the picture' : 'Pause the picture'} onClick={() => setStill(!still)}>{still ? 'Play' : 'Pause'}</button>
      </p>
    </>
  );
}
