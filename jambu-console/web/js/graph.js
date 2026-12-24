/**
 * 🧠 JAMBU CORE CONSOLE — CÓRTEX NEURAL RETRÔ 360° (OPÇÃO A: ATLAS ANATÔMICO VINTAGE)
 * Motor Canvas 2D HiDPI com projeção 3D Trackball livre:
 * silhueta 3D de cérebro humano em pontilhismo e sulcos corticais,
 * neurônios com dendritos orgânicos nos dois hemisférios, axônios curvados,
 * potenciais de ação sinápticos vivos, giro 360° livre, zoom amplo e drag elástico.
 */

window.JambuGraph = (function() {
  let container = null;
  let canvas = null;
  let ctx = null;
  let grainCanvas = null;
  let bgMeshImg = null;
  let bgMeshLoaded = false;

  (function preloadNeuralMeshBg() {
    if (typeof Image === 'undefined') return;
    bgMeshImg = new Image();
    bgMeshImg.onload = () => { bgMeshLoaded = true; };
    bgMeshImg.src = 'assets/bg_neural_mesh.jpg?v=neural1';
  })();

  let width = 960;
  let height = 640;
  let dpr = Math.min(window.devicePixelRatio || 1, 2);

  let nodes = [];
  let links = [];
  let nodeMap = new Map();

  let selectedNode = null;
  let selectedLink = null;
  let hoveredNode = null;
  let hoveredLink = null;
  const highlightNodes = new Set();
  const highlightLinks = new Set();
  const searchMatches = new Set();
  let isSearchActive = false;
  let currentCategoryFilter = 'all';

  let autoRotationActive = true;
  let rafId = null;
  let corePulseTime = 0;

  // Câmera Orbital 3D Trackball por Quaternion (360° livre em todos os eixos, zero trava)
  const DEFAULT_QUAT = { qx: 0.06, qy: 0.22, qz: 0, qw: 0.9736 };
  const DEFAULT_TARGET = { x: 0, y: -8, z: 0 };
  const cam = {
    qx: DEFAULT_QUAT.qx,
    qy: DEFAULT_QUAT.qy,
    qz: DEFAULT_QUAT.qz,
    qw: DEFAULT_QUAT.qw,
    velX: 0,
    velY: 0,
    dist: 405,
    tx: DEFAULT_TARGET.x,
    ty: DEFAULT_TARGET.y,
    tz: DEFAULT_TARGET.z,
    targetDist: 405,
    targetTx: DEFAULT_TARGET.x,
    targetTy: DEFAULT_TARGET.y,
    targetTz: DEFAULT_TARGET.z
  };

  let m00 = 1, m01 = 0, m02 = 0;
  let m10 = 0, m11 = 1, m12 = 0;
  let m20 = 0, m21 = 0, m22 = 1;

  function normalizeQuat() {
    const len = Math.hypot(cam.qx, cam.qy, cam.qz, cam.qw) || 1;
    cam.qx /= len; cam.qy /= len; cam.qz /= len; cam.qw /= len;
  }

  function applyScreenRotation(angleY, angleX) {
    if (Math.abs(angleY) > 1e-6) {
      const sy = Math.sin(angleY * 0.5);
      const cy = Math.cos(angleY * 0.5);
      const nx = cy * cam.qx + sy * cam.qz;
      const ny = cy * cam.qy + sy * cam.qw;
      const nz = cy * cam.qz - sy * cam.qx;
      const nw = cy * cam.qw - sy * cam.qy;
      cam.qx = nx; cam.qy = ny; cam.qz = nz; cam.qw = nw;
    }
    if (Math.abs(angleX) > 1e-6) {
      const sx = Math.sin(angleX * 0.5);
      const cx = Math.cos(angleX * 0.5);
      const nx = cx * cam.qx + sx * cam.qw;
      const ny = cx * cam.qy - sx * cam.qz;
      const nz = cx * cam.qz + sx * cam.qy;
      const nw = cx * cam.qw - sx * cam.qx;
      cam.qx = nx; cam.qy = ny; cam.qz = nz; cam.qw = nw;
    }
    normalizeQuat();
  }

  function updateRotationMatrix() {
    const x = cam.qx, y = cam.qy, z = cam.qz, w = cam.qw;
    const xx = x * x, yy = y * y, zz = z * z;
    const xy = x * y, xz = x * z, yz = y * z;
    const wx = w * x, wy = w * y, wz = w * z;
    m00 = 1 - 2 * (yy + zz); m01 = 2 * (xy - wz);     m02 = 2 * (xz + wy);
    m10 = 2 * (xy + wz);     m11 = 1 - 2 * (xx + zz); m12 = 2 * (yz - wx);
    m20 = 2 * (xz - wy);     m21 = 2 * (yz + wx);     m22 = 1 - 2 * (xx + yy);
  }

  let isDragging = false;
  let dragMode = 'orbit'; // 'orbit' | 'pan' | 'node'
  let draggedNode = null;
  let dragMoved = false;
  let dragStartX = 0;
  let dragStartY = 0;
  let lastDragX = 0;
  let lastDragY = 0;
  let camStartTx = 0;
  let camStartTy = 0;

  // Elementos procedurais do Cérebro Anatômico 3D
  let cortexDots = [];
  let cortexSulci = [];
  let impulses = [];
  let shockwaves = [];

  const SQUAD_IDS = new Set(['backend', 'frontend', 'sysops', 'qa', 'secops', 'bi', 'finops', 'frellas', 'suporte']);
  const EGM_IDS = new Set(['egm-bootstrap', 'egm-codebase', 'egm-synthesizer', 'agent-secretario']);
  const SERVICE_IDS = new Set(['traefik', 'postgres', 'redis', 'evolution', 'n8n', 'jambu-mcp', 'jambu-console', 'portainer']);

  // Paleta Atlas Anatômico Retrô (quente, orgânica e legível sobre carvão/sépia)
  const RETRO_NEURON_COLORS = {
    'lucy-core':        '#ffe394', // Núcleo Talâmico Dourado
    // Hemisfério Esquerdo — Cognição & Squad (tons quentes e turquesa vintage)
    'backend':          '#5ee4d8',
    'frontend':         '#68dfa8',
    'sysops':           '#74b9f5',
    'qa':               '#95d0ff',
    'secops':           '#e86a78',
    'bi':               '#f4b25c',
    'finops':           '#56cbbd',
    'frellas':          '#c9d870',
    'suporte':          '#7bc4e8',
    'egm-bootstrap':    '#df7cb5',
    'egm-codebase':     '#b992f0',
    'egm-synthesizer':  '#dcb6f7',
    'agent-secretario': '#f0a6be',
    // Hemisfério Direito — Execução & Infra Swarm (terracota, âmbar, azul atlas)
    'traefik':          '#64cfe8',
    'postgres':         '#769ff2',
    'redis':            '#ea6666',
    'evolution':        '#62d692',
    'n8n':              '#f0836c',
    'jambu-mcp':        '#f2a252',
    'jambu-console':    '#6ad4eb',
    'portainer':        '#7aa8f0'
  };

  const IMPULSE_PALETTE = ['#ffe28a', '#f0865c', '#68dfd4', '#f5ebd6'];

  // Posições anatômicas 3D dentro dos dois hemisférios cerebrais:
  // Centro = Jambu Core (Tálamo/Córtex Central)
  // Hemisfério Esquerdo (x < 0) = Squad de Especialistas & EGM
  // Hemisfério Direito (x > 0) = Serviços Swarm & Infraestrutura
  const BRAIN_LAYOUT_3D = {
    'lucy-core':        { x:    0, y:   -6, z:    0 },

    // Hemisfério Esquerdo (Cognição, Engenharia & Agentes)
    'frontend':         { x: -125, y: -102, z:   88 },
    'backend':          { x: -195, y:  -42, z:   35 },
    'qa':               { x: -158, y:  -88, z:  -68 },
    'secops':           { x: -182, y:   28, z:  -78 },
    'bi':               { x:  -95, y: -108, z:  -92 },
    'finops':           { x: -148, y:   74, z:   58 },
    'frellas':          { x:  -92, y:   68, z:  105 },
    'suporte':          { x: -165, y:   22, z:  112 },
    'sysops':           { x:  -72, y:  -22, z: -124 },

    // Ponte / Corpo Caloso — Enxame EGM
    'egm-bootstrap':    { x:  -68, y:  -52, z:   62 },
    'egm-codebase':     { x:   58, y:  -56, z:  -48 },
    'egm-synthesizer':  { x:   64, y:   36, z:   66 },
    'agent-secretario': { x:  -64, y:   38, z:  -56 },

    // Hemisfério Direito (Infraestrutura, MCP, Console & Swarm)
    'jambu-console':    { x:  118, y: -112, z:   92 },
    'jambu-mcp':        { x:  196, y:  -22, z:   54 },
    'traefik':          { x:  175, y:  -74, z:  -78 },
    'postgres':         { x:  186, y:   46, z:  -72 },
    'redis':            { x:  152, y:   76, z:   52 },
    'evolution':        { x:   96, y:   66, z:  108 },
    'n8n':              { x:  168, y:   18, z:  108 },
    'portainer':        { x:   82, y: -118, z:  -96 }
  };

  function isNodeInCategory(n, cat) {
    if (!cat || cat === 'all') return true;
    if (!n) return false;
    if (cat === 'project') return Boolean(n.isProjectNode);
    if (cat === 'task') return Boolean(n.isMemoryNode && !n.isProjectNode);
    if (n.isMemoryNode) return false;
    if (cat === 'core') return n.id === 'lucy-core';
    if (cat === 'squad') return SQUAD_IDS.has(n.id);
    if (cat === 'egm') return EGM_IDS.has(n.id);
    if (cat === 'agent') return n.id === 'lucy-core' || SQUAD_IDS.has(n.id) || EGM_IDS.has(n.id) || n.isAgent === true || n.type === 'agent';
    if (cat === 'service') return SERVICE_IDS.has(n.id) || (!n.isAgent && n.type !== 'agent' && n.id !== 'lucy-core');
    return true;
  }

  function isLinkInCategory(link, cat) {
    if (!cat || cat === 'all') return true;
    const src = typeof link.source === 'object' ? link.source : nodeMap.get(link.source);
    const tgt = typeof link.target === 'object' ? link.target : nodeMap.get(link.target);
    if (!src || !tgt) return false;

    if (cat === 'project') return Boolean(link.isProjectLink || src.isProjectNode || tgt.isProjectNode);
    if (cat === 'task') return Boolean((src.isMemoryNode && !src.isProjectNode) || (tgt.isMemoryNode && !tgt.isProjectNode));
    if (cat === 'agent') return isNodeInCategory(src, 'agent') && isNodeInCategory(tgt, 'agent');
    if (cat === 'core') return src.id === 'lucy-core' || tgt.id === 'lucy-core';
    if (cat === 'squad') {
      const s = isNodeInCategory(src, 'squad'), t = isNodeInCategory(tgt, 'squad');
      return (s && t) || (s && tgt.id === 'lucy-core') || (t && src.id === 'lucy-core');
    }
    if (cat === 'egm') {
      const s = isNodeInCategory(src, 'egm'), t = isNodeInCategory(tgt, 'egm');
      return (s && t) || (s && tgt.id === 'lucy-core') || (t && src.id === 'lucy-core');
    }
    if (cat === 'service') {
      const s = isNodeInCategory(src, 'service'), t = isNodeInCategory(tgt, 'service');
      return (s && t) || (s && tgt.id === 'lucy-core') || (t && src.id === 'lucy-core');
    }
    return false;
  }

  function cleanRetroLabel(name, id) {
    let raw = String(name || id || '');
    raw = raw.replace(/[\u{1F100}-\u{1FAFF}\u{2600}-\u{27BF}\u{FE0F}]/gu, '').trim();
    raw = raw.replace(/\s*\([^)]*\)\s*/g, ' ').trim();
    if (id === 'lucy-core') return 'JAMBU CORE';
    if (raw.length > 18) {
      raw = raw.split(/\s+/).slice(0, 2).join(' ');
    }
    return raw.toUpperCase();
  }

  function getRetroColor(node) {
    return RETRO_NEURON_COLORS[node.id] || node.color || '#68dfd4';
  }

  function hexToRgba(hex, alpha) {
    const clean = (hex || '#ffffff').replace('#', '');
    const full = clean.length === 3
      ? clean.split('').map(c => c + c).join('')
      : clean.padEnd(6, 'f');
    const num = parseInt(full, 16);
    const r = (num >> 16) & 255;
    const g = (num >> 8) & 255;
    const b = num & 255;
    return `rgba(${r}, ${g}, ${b}, ${alpha})`;
  }

  function getBaseFitDist() {
    const minDim = Math.min(width, height);
    if (minDim < 380) return 465;
    if (minDim < 480) return 420;
    return 405;
  }

  function getFocalLength() {
    return Math.min(width, height) * 0.98;
  }

  function getCosmicCenterCamera() {
    return {
      pos: { x: DEFAULT_TARGET.x, y: DEFAULT_TARGET.y, z: getBaseFitDist() },
      lookAt: { x: DEFAULT_TARGET.x, y: DEFAULT_TARGET.y, z: DEFAULT_TARGET.z }
    };
  }

  function project3D(wx, wy, wz) {
    const dx = wx - cam.tx;
    const dy = wy - cam.ty;
    const dz = wz - cam.tz;

    const rx = m00 * dx + m01 * dy + m02 * dz;
    const ry = m10 * dx + m11 * dy + m12 * dz;
    const rz = m20 * dx + m21 * dy + m22 * dz;

    const zCam = rz + cam.dist;
    if (zCam < 18) return null;

    const focal = getFocalLength();
    const scale = focal / zCam;
    return {
      x: width * 0.445 + rx * scale,
      y: height * 0.495 + ry * scale,
      z: zCam,
      scale
    };
  }

  function buildPaperGrainTexture() {
    const gc = document.createElement('canvas');
    gc.width = 220;
    gc.height = 220;
    const gctx = gc.getContext('2d');
    const imgData = gctx.createImageData(gc.width, gc.height);
    const data = imgData.data;
    for (let i = 0; i < data.length; i += 4) {
      const v = Math.random() * 255;
      data[i] = v;
      data[i + 1] = v * 0.95;
      data[i + 2] = v * 0.88;
      data[i + 3] = Math.random() < 0.45 ? 18 : 6;
    }
    gctx.putImageData(imgData, 0, 0);
    return gc;
  }

  // Ponto anatômico na superfície de um hemisfério cerebral em perfil 3D
  // Eixo X: anteroposterior (-X = lobo frontal, +X = lobo occipital)
  // Eixo Y: vertical (-Y = topo parietal, +Y = base temporal/orbital)
  // Eixo Z: lateral inter-hemisférico (side: -1 = hemisfério esquerdo, +1 = direito)
  function brainSurfacePoint(side, theta, phi, radialScale) {
    const sx = Math.sin(phi) * Math.cos(theta); // -1 frontal .. +1 occipital
    const sy = Math.cos(phi);                   // -1 topo .. +1 base
    const sz = Math.abs(Math.sin(phi) * Math.sin(theta)); // 0 linha média .. 1 face lateral

    // Dimensões base do hemisfério
    let x = sx * 208;
    let y = sy * 136;
    let z = sz * 124 + 14; // fissura longitudinal no centro (z=0)

    // 1. Curva da testa (lobo frontal arredondado e levemente mais estreito na frente)
    if (sx < -0.15) {
      const f = Math.min(1, (-sx - 0.15) / 0.85);
      z *= (1.0 - f * 0.22);
      // Base orbital frontal mais alta (recorte acima dos olhos)
      if (sy > 0.12) {
        y -= f * (sy - 0.12) * 58;
      }
    }

    // 2. Recorte inferior posterior (encaixe anatômico do cerebelo sob o lobo occipital)
    if (sx > 0.22 && sy > 0.10) {
      const occ = Math.min(1, (sx - 0.22) / 0.78);
      y -= occ * (sy - 0.10) * 66;
    }

    // 3. Lobo temporal saliente na base média (formato clássico de "polegar" lateral)
    const tempX = Math.exp(-Math.pow((sx - 0.02) / 0.42, 2));
    const tempY = Math.exp(-Math.pow((sy - 0.48) / 0.34, 2));
    const tempBulge = tempX * tempY;
    y += tempBulge * 26;
    z += tempBulge * 22;

    // 4. Fissura lateral de Sylvius (sulco profundo separando temporal de frontal/parietal)
    const sylviusLine = 0.18 - sx * 0.28;
    const distSylvius = Math.abs(sy - sylviusLine);
    if (sx > -0.58 && sx < 0.45 && distSylvius < 0.14 && sz > 0.35) {
      const groove = (1 - distSylvius / 0.14) * 14;
      z -= groove * 0.85;
      y += groove * 0.2;
    }

    // 5. Achatamento suave da base inferior geral
    if (y > 68) {
      y = 68 + (y - 68) * 0.45;
    }

    // 6. Dobras cerebrais (giros e sulcos corticais orgânicos)
    const gyri = 1.0 + 0.045 * Math.sin(sx * 11 + sy * 9 + sz * 5) * Math.cos(sy * 8 - sx * 6);
    x *= gyri * radialScale;
    y *= gyri * radialScale;
    z *= gyri * radialScale;

    // 7. Aprofunda a fissura inter-hemisférica no topo (entre os dois hemisférios)
    if (sz < 0.22 && sy < 0.15) {
      y += (0.22 - sz) * 38;
    }

    return { x, y: y - 20, z: side * z };
  }

  // Gera a malha 3D do cérebro em pontilhismo (Atlas Anatômico Vintage) + sulcos + cerebelo + tronco
  function buildBrainAnatomy() {
    cortexDots = [];
    cortexSulci = [];
    const inkPalette = ['#f2e8d2', '#e4d2b0', '#d4b88c', '#c6a57a', '#dfd4be'];

    // 1. Pontilhismo anatômico dos 2 hemisférios corticais (1400 pontos para silhueta nítida)
    for (let i = 0; i < 1400; i++) {
      const side = (i % 2 === 0) ? -1 : 1;
      const theta = Math.random() * Math.PI * 2;
      const phi = Math.acos(2 * Math.random() - 1);
      const rScale = Math.random() < 0.90 ? (0.98 + Math.random() * 0.04) : (0.68 + Math.random() * 0.28);
      const pt = brainSurfacePoint(side, theta, phi, rScale);

      const ridge = 0.5 + 0.5 * Math.sin(pt.x * 0.055 + pt.y * 0.065);
      cortexDots.push({
        x: pt.x,
        y: pt.y,
        z: pt.z,
        size: ridge > 0.68 ? (0.62 + Math.random() * 0.34) : (0.30 + Math.random() * 0.32),
        alpha: 0.08 + ridge * 0.18,
        color: inkPalette[Math.floor(Math.random() * inkPalette.length)],
        phase: Math.random() * Math.PI * 2
      });
    }

    // 2. Cerebelo estriado (encaixado na base occipital) & Tronco Encefálico (260 pontos)
    for (let i = 0; i < 260; i++) {
      const isStem = i >= 190;
      let x, y, z;
      if (!isStem) {
        const side = (i % 2 === 0) ? -1 : 1;
        const a = Math.random() * Math.PI * 2;
        const b = Math.acos(2 * Math.random() - 1);
        x = 112 + Math.sin(b) * Math.cos(a) * 64;
        y = 74 + Math.cos(b) * 40;
        z = side * (Math.abs(Math.sin(b) * Math.sin(a)) * 68 + 8);
      } else {
        // Tronco encefálico (ponte + bulbo) descendo levemente inclinado para trás
        const t = Math.random();
        const a = Math.random() * Math.PI * 2;
        const bulge = t < 0.38 ? (1 + Math.sin((t / 0.38) * Math.PI) * 0.32) : (1 - (t - 0.38) * 0.35);
        const r = 22 * bulge;
        x = 24 + t * 26 + Math.cos(a) * r;
        y = 58 + t * 96;
        z = Math.sin(a) * r;
      }
      cortexDots.push({
        x, y, z,
        size: isStem ? (0.35 + Math.random() * 0.32) : (0.42 + Math.random() * 0.35),
        alpha: isStem ? (0.10 + Math.random() * 0.14) : (0.12 + Math.random() * 0.18),
        color: isStem ? '#cbb490' : '#e2c99e',
        phase: Math.random() * Math.PI * 2
      });
    }

    // 3. Contornos anatômicos + Sulcos/Giros corticais + Estrias do Cerebelo (gravura científica 3D)
    for (const side of [-1, 1]) {
      // 3a. Contorno sagital de perfil de cada hemisfério (define imediatamente a forma de cérebro)
      const profilePts = [];
      for (let k = 0; k <= 48; k++) {
        const a = (k / 48) * Math.PI * 2;
        const phi = Math.max(0.08, Math.min(Math.PI - 0.08, Math.acos(Math.sin(a) * 0.96)));
        const theta = Math.cos(a) >= 0 ? (0.38 + Math.abs(Math.sin(a)) * 0.25) : (Math.PI - 0.38 - Math.abs(Math.sin(a)) * 0.25);
        profilePts.push(brainSurfacePoint(side, theta, phi, 1.015));
      }
      cortexSulci.push({ pts: profilePts, kind: 'contour' });

      // 3b. Fissura lateral de Sylvius (curva clássica separando o lobo temporal)
      const sylviusPts = [];
      for (let k = 0; k <= 18; k++) {
        const u = k / 18;
        const sx = -0.52 + u * 0.94;
        const sy = 0.22 - u * 0.30 + Math.sin(u * Math.PI) * 0.06;
        const phi = Math.acos(Math.max(-0.98, Math.min(0.98, sy)));
        const theta = Math.atan2(Math.sqrt(Math.max(0.05, 1 - sx * sx - sy * sy)), sx);
        sylviusPts.push(brainSurfacePoint(side, theta, phi, 1.01));
      }
      cortexSulci.push({ pts: sylviusPts, kind: 'contour' });

      // 3c. Sulco Central de Rolando (desce do topo parietal em direção ao lobo temporal)
      const rolandoPts = [];
      for (let k = 0; k <= 16; k++) {
        const u = k / 16;
        const sx = 0.14 - u * 0.24 + Math.sin(u * Math.PI * 2) * 0.04;
        const sy = -0.88 + u * 0.96;
        const phi = Math.acos(Math.max(-0.98, Math.min(0.98, sy)));
        const theta = Math.atan2(Math.sqrt(Math.max(0.08, 1 - sx * sx - sy * sy)), sx);
        rolandoPts.push(brainSurfacePoint(side, theta, phi, 1.01));
      }
      cortexSulci.push({ pts: rolandoPts, kind: 'contour' });

      // 3d. Giros e sulcos sinuosos distribuídos pelos lobos (frontal, parietal, temporal, occipital)
      for (let s = 0; s < 16; s++) {
        const linePts = [];
        const basePhi = 0.36 + (s / 16) * 2.25;
        const baseTheta = 0.25 + ((s * 0.61) % 2.4);
        const steps = 16;
        for (let k = 0; k <= steps; k++) {
          const u = k / steps;
          const theta = baseTheta + (u - 0.5) * 1.15 + Math.sin(u * Math.PI * 3 + s) * 0.14;
          const phi = Math.max(0.22, Math.min(Math.PI - 0.28, basePhi + Math.sin(u * Math.PI * 2 + s * 1.3) * 0.16));
          linePts.push(brainSurfacePoint(side, theta, phi, 1.01));
        }
        cortexSulci.push({ pts: linePts, kind: 'sulcus' });
      }

      // 3e. Estrias paralelas (folias) características do cerebelo
      for (let f = 0; f < 6; f++) {
        const foliaPts = [];
        const fy = 48 + f * 10;
        const dyNorm = (fy - 74) / 40;
        const span = Math.sqrt(Math.max(0.15, 1 - dyNorm * dyNorm));
        for (let k = 0; k <= 12; k++) {
          const u = (k / 12) * Math.PI;
          const x = 112 + Math.cos(u) * 62 * span;
          const z = side * (Math.sin(u) * 64 * span + 10);
          foliaPts.push({ x, y: fy + Math.sin(u * 2) * 2, z });
        }
        cortexSulci.push({ pts: foliaPts, kind: 'cerebellum' });
      }
    }

    // 3f. Contorno do Tronco Encefálico (frente e verso)
    for (const edge of [-1, 1]) {
      const stemPts = [];
      for (let k = 0; k <= 12; k++) {
        const t = k / 12;
        const bulge = t < 0.38 ? (1 + Math.sin((t / 0.38) * Math.PI) * 0.34) : (1 - (t - 0.38) * 0.35);
        const x = 24 + t * 26 + edge * 21 * bulge;
        const y = 58 + t * 96;
        stemPts.push({ x, y, z: 0 });
      }
      cortexSulci.push({ pts: stemPts, kind: 'contour' });
    }
  }

  function buildImpulses() {
    impulses = [];
    links.forEach((link, idx) => {
      if (link.isMemoryLink && !link.isProjectLink) {
        // Flashes sutis em trânsito nas sinapses de tarefas (1 impulso delicado por conexão)
        impulses.push({
          link,
          progress: Math.random(),
          speed: 0.00018 + Math.random() * 0.00022,
          color: link.isActiveTaskLink ? '#6ee2d8' : '#e6d7b8',
          reverse: (idx % 2 === 1),
          tailFrac: 0.14 + Math.random() * 0.08,
          width: link.isActiveTaskLink ? 0.55 : 0.42,
          firedThisCycle: false
        });
        return;
      }
      const count = link.isProjectLink ? 2 : (idx % 3 === 0 ? 2 : 1);
      for (let c = 0; c < count; c++) {
        impulses.push({
          link,
          progress: Math.random(),
          speed: 0.00024 + Math.random() * 0.00024,
          color: link.isProjectLink ? '#ffe394' : IMPULSE_PALETTE[(idx + c) % IMPULSE_PALETTE.length],
          reverse: (c % 2 === 1),
          tailFrac: 0.12 + Math.random() * 0.07,
          width: 0.50 + Math.random() * 0.28,
          firedThisCycle: false
        });
      }
    });
  }

  // Ponto de controle 3D para curvar suavemente o axônio acompanhando o volume cerebral
  function getAxonControlPoint(a, b, idx) {
    const mx = (a.x + b.x) * 0.5;
    const my = (a.y + b.y) * 0.5;
    const mz = (a.z + b.z) * 0.5;
    const mag = Math.hypot(mx, my, mz) || 1;
    const bow = (idx % 2 === 0 ? 1 : -1) * 18 + 14;
    return {
      x: mx + (mx / mag) * bow,
      y: my + (my / mag) * bow - 10,
      z: mz + (mz / mag) * bow
    };
  }

  function evalQuadBezier3D(a, c, b, t) {
    const u = 1 - t;
    return {
      x: u * u * a.x + 2 * u * t * c.x + t * t * b.x,
      y: u * u * a.y + 2 * u * t * c.y + t * t * b.y,
      z: u * u * a.z + 2 * u * t * c.z + t * t * b.z
    };
  }

  function findNodeAt(sx, sy) {
    let best = null;
    let bestZ = Infinity;
    for (let i = 0; i < nodes.length; i++) {
      const n = nodes[i];
      if (!n._proj) continue;
      const isTouch = ('ontouchstart' in window) || window.innerWidth < 768;
      const minHit = n.isMemoryNode ? (n.isProjectNode ? (isTouch ? 22 : 14) : (isTouch ? 18 : 10)) : (isTouch ? 24 : 16);
      const hitRadius = Math.max(
        minHit,
        (n.id === 'lucy-core' ? 28 : (n.isMemoryNode ? (n.isProjectNode ? 18 : 12) : 20)) * n._proj.scale
      );
      const d = Math.hypot(sx - n._proj.x, sy - n._proj.y);
      if (d <= hitRadius && n._proj.z < bestZ) {
        best = n;
        bestZ = n._proj.z;
      }
    }
    return best;
  }

  function distToSegment(px, py, x1, y1, x2, y2) {
    const dx = x2 - x1;
    const dy = y2 - y1;
    const lenSq = dx * dx + dy * dy;
    if (lenSq === 0) return Math.hypot(px - x1, py - y1);
    let t = ((px - x1) * dx + (py - y1) * dy) / lenSq;
    t = Math.max(0, Math.min(1, t));
    return Math.hypot(px - (x1 + t * dx), py - (y1 + t * dy));
  }

  function findLinkAt(sx, sy) {
    let best = null;
    let bestDist = 12;
    const segments = 8;
    for (let i = 0; i < links.length; i++) {
      const l = links[i];
      const src = typeof l.source === 'object' ? l.source : nodeMap.get(l.source);
      const tgt = typeof l.target === 'object' ? l.target : nodeMap.get(l.target);
      if (!src || !tgt || !src._proj || !tgt._proj) continue;

      if (l._ctrl3D) {
        let prevP = src._proj;
        for (let s = 1; s <= segments; s++) {
          const t = s / segments;
          const curP = s === segments
            ? tgt._proj
            : (() => {
                const pt = evalQuadBezier3D(src, l._ctrl3D, tgt, t);
                return project3D(pt.x, pt.y, pt.z);
              })();
          if (prevP && curP) {
            const d = distToSegment(sx, sy, prevP.x, prevP.y, curP.x, curP.y);
            if (d < bestDist) {
              best = l;
              bestDist = d;
            }
          }
          prevP = curP;
        }
      } else {
        const d = distToSegment(sx, sy, src._proj.x, src._proj.y, tgt._proj.x, tgt._proj.y);
        if (d < bestDist) {
          best = l;
          bestDist = d;
        }
      }
    }
    return best;
  }

  function escapeHtml(str) {
    return String(str || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function hideLinkPanel() {
    const linkTooltip = document.getElementById('link-tooltip');
    if (linkTooltip) {
      linkTooltip.classList.add('hidden', 'pointer-events-none');
      linkTooltip.classList.remove('pointer-events-auto');
      linkTooltip.innerHTML = '';
    }
  }

  function selectLink(link) {
    if (!link) return;
    selectedLink = link;
    selectedNode = null;
    highlightNodes.clear();
    highlightLinks.clear();
    highlightLinks.add(link);

    const src = typeof link.source === 'object' ? link.source : nodeMap.get(link.source);
    const tgt = typeof link.target === 'object' ? link.target : nodeMap.get(link.target);
    if (src) {
      highlightNodes.add(src);
      pulseNode(src);
    }
    if (tgt) {
      highlightNodes.add(tgt);
      pulseNode(tgt);
    }

    if (src && tgt) {
      cam.targetTx = (src.x + tgt.x) * 0.5;
      cam.targetTy = (src.y + tgt.y) * 0.5;
      cam.targetTz = ((src.z || 0) + (tgt.z || 0)) * 0.5;
      cam.targetDist = 340;
    }

    if (typeof window.closeGraphDrawer === 'function') window.closeGraphDrawer();
    if (typeof window.closeGraphNodePanel === 'function') {
      window.closeGraphNodePanel(false);
    } else {
      const panel = document.getElementById('graph-node-panel');
      if (panel) {
        panel.classList.add('opacity-0', 'translate-x-4');
        setTimeout(() => panel.classList.add('hidden'), 250);
      }
    }
    if (window.JambuUI && typeof window.JambuUI.closeDrawer === 'function') {
      window.JambuUI.closeDrawer();
    }

    const linkTooltip = document.getElementById('link-tooltip');
    if (linkTooltip) {
      const srcLabel = escapeHtml(src ? (src._retroLabel || src.name || src.id) : '?');
      const tgtLabel = escapeHtml(tgt ? (tgt._retroLabel || tgt.name || tgt.id) : '?');
      const linkName = escapeHtml(link.name || 'Sinapse');
      const rps = Number(link.rps) || 35;

      linkTooltip.classList.remove('hidden', 'pointer-events-none');
      linkTooltip.classList.add('pointer-events-auto');
      linkTooltip.innerHTML = `
        <div class="rounded-xl border border-[#4a3728] bg-[#161412]/95 text-[#f3ebd8] px-3 py-2.5 shadow-2xl space-y-2 max-w-xs">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <div class="text-[11px] font-bold text-[#ffe394] truncate">⚡ ${linkName}</div>
              <div class="text-[10px] font-mono text-[#a39887]">${rps} req/s · Conexão Sináptica</div>
            </div>
            <button type="button" onclick="window.JambuGraph && window.JambuGraph.clearFocus()" class="text-[#a39887] hover:text-white text-xs px-1 rounded cursor-pointer" title="Fechar">✕</button>
          </div>
          <div class="flex items-center gap-1.5 flex-wrap text-[10px] font-mono">
            ${src ? `<button type="button" data-node-id="${escapeHtml(src.id)}" onclick="window.JambuGraph && window.JambuGraph.focusNodeById(this.dataset.nodeId, true)" class="px-2 py-1 rounded-lg bg-[#241f1b] hover:bg-[#E0684B]/30 border border-[#4a3728] text-[#f3ebd8] cursor-pointer transition" title="Abrir telemetria de origem">${srcLabel}</button>` : `<span>${srcLabel}</span>`}
            <span class="text-[#E0684B]">→</span>
            ${tgt ? `<button type="button" data-node-id="${escapeHtml(tgt.id)}" onclick="window.JambuGraph && window.JambuGraph.focusNodeById(this.dataset.nodeId, true)" class="px-2 py-1 rounded-lg bg-[#241f1b] hover:bg-[#E0684B]/30 border border-[#4a3728] text-[#f3ebd8] cursor-pointer transition" title="Abrir telemetria de destino">${tgtLabel}</button>` : `<span>${tgtLabel}</span>`}
          </div>
        </div>
      `;
    }
  }

  // --- DESENHO DO NEURÔNIO RETRÔ (SOMA + DENDRITOS ORGÂNICOS + PULSO SINÁPTICO) ---
  function drawRetroNeuron(x, y, baseRadius, colorHex, alpha, isCore, isHighlighted, fireBoost, now, phaseOffset) {
    ctx.save();
    ctx.translate(x, y);
    ctx.globalAlpha = Math.max(0.06, Math.min(1, alpha));

    const breathe = 1 + Math.sin(now * 0.0025 + phaseOffset) * (isCore ? 0.06 : 0.04) + fireBoost * 0.24;
    const r = baseRadius * breathe;

    // 1. Halo sináptico suave em gouache (acende quando recebe potencial de ação!)
    const haloRadius = r * (isCore ? 2.75 : (2.05 + fireBoost * 0.95));
    const halo = ctx.createRadialGradient(0, 0, 0, 0, 0, haloRadius);
    halo.addColorStop(0.0, hexToRgba('#fff9e6', 0.85 + fireBoost * 0.15));
    halo.addColorStop(0.28, hexToRgba(colorHex, 0.50 + fireBoost * 0.30));
    halo.addColorStop(0.62, hexToRgba(colorHex, 0.12 + fireBoost * 0.12));
    halo.addColorStop(1.0, hexToRgba(colorHex, 0.0));
    ctx.fillStyle = halo;
    ctx.beginPath();
    ctx.arc(0, 0, haloRadius, 0, Math.PI * 2);
    ctx.fill();

    // 2. Dendritos orgânicos sutis (ramificações delicadas saindo do soma)
    const dendriteCount = isCore ? 6 : 4;
    ctx.save();
    ctx.strokeStyle = hexToRgba(colorHex, 0.25 + fireBoost * 0.35);
    ctx.lineWidth = Math.max(0.4, r * 0.075);
    ctx.lineCap = 'round';
    for (let d = 0; d < dendriteCount; d++) {
      const a = (d / dendriteCount) * Math.PI * 2 + phaseOffset * 0.7;
      const len = r * (isCore ? 1.32 : 1.12) * (0.85 + 0.18 * Math.sin(d * 2.3 + phaseOffset));
      const mx = Math.cos(a + 0.14) * (len * 0.55);
      const my = Math.sin(a + 0.14) * (len * 0.55);
      const ex = Math.cos(a) * len;
      const ey = Math.sin(a) * len;
      ctx.beginPath();
      ctx.moveTo(Math.cos(a) * r * 0.55, Math.sin(a) * r * 0.55);
      ctx.quadraticCurveTo(mx, my, ex, ey);
      ctx.stroke();

      // Micro terminal sináptico delicado na ponta do dendrito
      const lightTheme = !document.documentElement.classList.contains('dark');
      ctx.fillStyle = lightTheme ? hexToRgba('#3d2f22', 0.45 + fireBoost * 0.30) : hexToRgba('#fff7df', 0.35 + fireBoost * 0.35);
      ctx.beginPath();
      ctx.arc(ex, ey, Math.max(0.4, r * 0.075), 0, Math.PI * 2);
      ctx.fill();
    }
    ctx.restore();

    // 3. Corpo celular (Soma) com borda vintage de gravura + núcleo luminoso
    const lightTheme = !document.documentElement.classList.contains('dark');
    const somaR = r * 0.70;
    const somaGrad = ctx.createRadialGradient(-somaR * 0.2, -somaR * 0.2, 0, 0, 0, somaR);
    somaGrad.addColorStop(0.0, lightTheme ? '#fffaf0' : '#fffdf5');
    somaGrad.addColorStop(0.45, colorHex);
    somaGrad.addColorStop(1.0, lightTheme ? hexToRgba('#2b231b', 0.72) : hexToRgba(colorHex, 0.75));
    ctx.fillStyle = somaGrad;
    ctx.beginPath();
    ctx.arc(0, 0, somaR, 0, Math.PI * 2);
    ctx.fill();

    ctx.strokeStyle = lightTheme ? hexToRgba('#3d2f22', 0.65) : hexToRgba('#fff7e2', 0.60);
    ctx.lineWidth = isCore ? 1.15 : 0.75;
    ctx.stroke();

    // 4. Anel de atividade cortical no núcleo ou neurônio focado
    if (isCore) {
      ctx.save();
      ctx.rotate(now * 0.00025);
      ctx.setLineDash([3, 5]);
      ctx.strokeStyle = lightTheme ? 'rgba(146, 84, 14, 0.55)' : 'rgba(255, 228, 152, 0.38)';
      ctx.lineWidth = 1.1;
      ctx.beginPath();
      ctx.arc(0, 0, r * 1.85, 0, Math.PI * 2);
      ctx.stroke();
      ctx.restore();
    }

    if (isHighlighted) {
      ctx.save();
      ctx.rotate(-now * 0.0006);
      ctx.setLineDash([4, 4]);
      ctx.strokeStyle = lightTheme ? hexToRgba('#b45309', 0.90) : hexToRgba('#ffe394', 0.90);
      ctx.lineWidth = 1.35;
      ctx.beginPath();
      ctx.arc(0, 0, r * 1.72, 0, Math.PI * 2);
      ctx.stroke();
      ctx.restore();
    }

    ctx.restore();
  }

  // --- LOOP PRINCIPAL DE RENDERIZAÇÃO DO CÓRTEX NEURAL 3D (60 FPS) ---
  function render(now) {
    rafId = requestAnimationFrame(render);
    if (!ctx) return;

    // Inércia pós-arraste + rotação lenta de inspeção anatômica
    if (!isDragging) {
      if (Math.abs(cam.velY) > 0.00005 || Math.abs(cam.velX) > 0.00005) {
        applyScreenRotation(cam.velY, cam.velX);
        cam.velY *= 0.92;
        cam.velX *= 0.92;
      } else if (autoRotationActive && !selectedNode && !selectedLink) {
        applyScreenRotation(0.0011, 0);
      }
    }

    cam.dist += (cam.targetDist - cam.dist) * 0.12;
    cam.tx += (cam.targetTx - cam.tx) * 0.12;
    cam.ty += (cam.targetTy - cam.ty) * 0.12;
    cam.tz += (cam.targetTz - cam.tz) * 0.12;
    updateRotationMatrix();

    // Física de mola elástica para neurônios soltos após arraste + decaimento do brilho sináptico
    for (let i = 0; i < nodes.length; i++) {
      const n = nodes[i];
      if (n._fireBoost > 0.005) {
        n._fireBoost *= 0.93;
      } else {
        n._fireBoost = 0;
      }
      if (n._returning && n !== draggedNode) {
        const dx = n.homeX - n.x;
        const dy = n.homeY - n.y;
        const dz = n.homeZ - n.z;
        n.vx = (n.vx || 0) * 0.78 + dx * 0.095;
        n.vy = (n.vy || 0) * 0.78 + dy * 0.095;
        n.vz = (n.vz || 0) * 0.78 + dz * 0.095;
        n.x += n.vx;
        n.y += n.vy;
        n.z += n.vz;
        if (Math.hypot(dx, dy, dz) < 0.35 && Math.hypot(n.vx, n.vy, n.vz) < 0.25) {
          n.x = n.homeX; n.y = n.homeY; n.z = n.homeZ;
          n.vx = 0; n.vy = 0; n.vz = 0;
          n._returning = false;
        }
      }
    }

    // 1. Fundo de prancha anatômica vintage responsivo ao tema (Escuro Estelar / Claro Pergaminho)
    const isLight = !document.documentElement.classList.contains('dark');
    ctx.fillStyle = isLight ? '#f6eedf' : '#090807';
    ctx.fillRect(0, 0, width, height);

    if (bgMeshLoaded && bgMeshImg && bgMeshImg.naturalWidth > 0) {
      const iw = bgMeshImg.naturalWidth;
      const ih = bgMeshImg.naturalHeight;
      const scaleCover = Math.max(width / iw, height / ih);
      const dw = iw * scaleCover;
      const dh = ih * scaleCover;
      const dx = (width - dw) * 0.5;
      const dy = (height - dh) * 0.5;
      ctx.save();
      ctx.globalAlpha = isLight ? 0.08 : 0.78;
      ctx.drawImage(bgMeshImg, dx, dy, dw, dh);
      ctx.restore();
    }

    const bgGrad = ctx.createRadialGradient(
      width * 0.5, height * 0.5, 20,
      width * 0.5, height * 0.5, Math.max(width, height) * 0.78
    );
    if (isLight) {
      bgGrad.addColorStop(0.0, 'rgba(252, 248, 239, 0.78)');
      bgGrad.addColorStop(0.55, 'rgba(244, 235, 218, 0.58)');
      bgGrad.addColorStop(1.0, 'rgba(229, 214, 187, 0.72)');
    } else {
      bgGrad.addColorStop(0.0, 'rgba(22, 18, 15, 0.42)');
      bgGrad.addColorStop(0.55, 'rgba(14, 12, 10, 0.28)');
      bgGrad.addColorStop(1.0, 'rgba(8, 7, 6, 0.48)');
    }
    ctx.fillStyle = bgGrad;
    ctx.fillRect(0, 0, width, height);

    // 2. Grade milimetrada sutil de atlas científico vintage
    ctx.save();
    ctx.strokeStyle = isLight ? 'rgba(92, 74, 52, 0.09)' : 'rgba(235, 222, 198, 0.028)';
    ctx.lineWidth = 1;
    const gridStep = 44;
    ctx.beginPath();
    for (let gx = (width * 0.5) % gridStep; gx < width; gx += gridStep) {
      ctx.moveTo(gx, 0); ctx.lineTo(gx, height);
    }
    for (let gy = (height * 0.5) % gridStep; gy < height; gy += gridStep) {
      ctx.moveTo(0, gy); ctx.lineTo(width, gy);
    }
    ctx.stroke();
    ctx.restore();

    // 3. Manchas sutis em gouache quente atrás dos hemisférios
    const washes = isLight ? [
      { x: width * 0.34, y: height * 0.48, r: width * 0.28, c: 'rgba(182, 92, 62, 0.06)' },
      { x: width * 0.66, y: height * 0.48, r: width * 0.28, c: 'rgba(32, 118, 124, 0.06)' },
      { x: width * 0.50, y: height * 0.48, r: width * 0.22, c: 'rgba(180, 126, 40, 0.06)' }
    ] : [
      { x: width * 0.34, y: height * 0.48, r: width * 0.28, c: 'rgba(182, 92, 62, 0.09)' },
      { x: width * 0.66, y: height * 0.48, r: width * 0.28, c: 'rgba(62, 128, 138, 0.08)' },
      { x: width * 0.50, y: height * 0.48, r: width * 0.22, c: 'rgba(205, 162, 82, 0.08)' }
    ];
    washes.forEach(w => {
      const g = ctx.createRadialGradient(w.x, w.y, 0, w.x, w.y, w.r);
      g.addColorStop(0, w.c);
      g.addColorStop(1, 'rgba(0,0,0,0)');
      ctx.fillStyle = g;
      ctx.fillRect(0, 0, width, height);
    });

    // 4. Contornos anatômicos, sulcos corticais e folias do cerebelo em 3D (gravura retrô)
    ctx.save();
    for (let s = 0; s < cortexSulci.length; s++) {
      const item = cortexSulci[s];
      const pts = Array.isArray(item) ? item : item.pts;
      const kind = Array.isArray(item) ? 'sulcus' : item.kind;
      if (isLight) {
        ctx.strokeStyle = kind === 'contour' ? 'rgba(74, 54, 34, 0.30)' : (kind === 'cerebellum' ? 'rgba(92, 68, 42, 0.24)' : 'rgba(112, 86, 56, 0.18)');
        ctx.lineWidth = kind === 'contour' ? 0.95 : 0.70;
      } else if (kind === 'contour') {
        ctx.strokeStyle = 'rgba(240, 222, 188, 0.10)';
        ctx.lineWidth = 0.75;
      } else if (kind === 'cerebellum') {
        ctx.strokeStyle = 'rgba(226, 200, 158, 0.07)';
        ctx.lineWidth = 0.55;
      } else {
        ctx.strokeStyle = 'rgba(232, 214, 182, 0.055)';
        ctx.lineWidth = 0.55;
      }
      ctx.beginPath();
      let started = false;
      for (let k = 0; k < pts.length; k++) {
        const p = project3D(pts[k].x, pts[k].y, pts[k].z);
        if (!p) { started = false; continue; }
        if (!started) { ctx.moveTo(p.x, p.y); started = true; }
        else { ctx.lineTo(p.x, p.y); }
      }
      ctx.stroke();
    }
    ctx.restore();

    // 5. Silhueta 3D do Cérebro em Pontilhismo (Stippling Anatômico)
    const isFocused = selectedNode !== null || selectedLink !== null;
    const isCategoryActive = currentCategoryFilter && currentCategoryFilter !== 'all';
    const cortexFocusMul = isFocused ? 0.58 : 1.0;

    for (let i = 0; i < cortexDots.length; i++) {
      const d = cortexDots[i];
      const p = project3D(d.x, d.y, d.z);
      if (!p || p.x < -10 || p.x > width + 10 || p.y < -10 || p.y > height + 10) continue;
      const depthAlpha = Math.max(0.18, Math.min(1.0, p.scale * 1.15));
      const shimmer = 0.85 + 0.15 * Math.sin(now * 0.0014 + d.phase);
      ctx.globalAlpha = d.alpha * depthAlpha * shimmer * cortexFocusMul * (isLight ? 1.55 : 1.0);
      ctx.fillStyle = isLight ? '#6b533b' : d.color;
      ctx.beginPath();
      ctx.arc(p.x, p.y, Math.max(0.35, d.size * Math.min(4.2, p.scale * 1.1)), 0, Math.PI * 2);
      ctx.fill();
    }
    ctx.globalAlpha = 1;

    // 6. Projeta todos os neurônios
    for (let i = 0; i < nodes.length; i++) {
      nodes[i]._proj = project3D(nodes[i].x, nodes[i].y, nodes[i].z);
    }

    // 7. Pulso periódico de atividade cortical no núcleo central
    if (autoRotationActive && now - corePulseTime > 3600) {
      corePulseTime = now;
      shockwaves.push({
        x: 0, y: -6, z: 0,
        color: isLight ? '#b45309' : '#ffe394',
        start: now,
        duration: 2600,
        maxRadius: 135
      });
    }

    // 8. Axônios / Fibras Nervosas Curvadas em 3D
    for (let i = 0; i < links.length; i++) {
      const l = links[i];
      const src = typeof l.source === 'object' ? l.source : nodeMap.get(l.source);
      const tgt = typeof l.target === 'object' ? l.target : nodeMap.get(l.target);
      if (!src || !tgt || !src._proj || !tgt._proj) continue;

      const ctrl3D = getAxonControlPoint(src, tgt, i);
      const ctrlP = project3D(ctrl3D.x, ctrl3D.y, ctrl3D.z);
      if (!ctrlP) continue;
      l._ctrl3D = ctrl3D;

      const isLinkHot = (hoveredLink === l) || (selectedLink === l) ||
        (hoveredNode && (src.id === hoveredNode.id || tgt.id === hoveredNode.id)) ||
        highlightLinks.has(l);

      let strokeStyle = isLight
        ? (l.isProjectLink
          ? (l.isProjectDoneLink ? 'rgba(180, 83, 9, 0.42)' : 'rgba(154, 72, 24, 0.34)')
          : (l.isActiveTaskLink
            ? 'rgba(15, 118, 110, 0.40)'
            : (l.isMemoryLink ? 'rgba(92, 74, 52, 0.22)' : 'rgba(74, 56, 38, 0.32)')))
        : (l.isProjectLink
          ? (l.isProjectDoneLink ? 'rgba(255, 227, 148, 0.14)' : 'rgba(232, 178, 106, 0.10)')
          : (l.isActiveTaskLink
            ? 'rgba(110, 226, 216, 0.12)'
            : (l.isMemoryLink ? 'rgba(216, 199, 166, 0.06)' : 'rgba(235, 222, 198, 0.11)')));
      let lineWidth = l.isProjectLink ? (isLight ? 0.85 : 0.55) : (l.isActiveTaskLink ? (isLight ? 0.78 : 0.48) : (l.isMemoryLink ? (isLight ? 0.55 : 0.35) : (isLight ? 0.85 : 0.60)));

      if (hoveredLink === l || selectedLink === l) {
        strokeStyle = isLight ? 'rgba(180, 83, 9, 0.88)' : 'rgba(255, 224, 132, 0.65)';
        lineWidth = l.isMemoryLink ? 1.15 : 1.55;
      } else if (isFocused || isCategoryActive) {
        if (isLinkHot) {
          strokeStyle = isLight
            ? (l.isProjectLink
              ? 'rgba(180, 83, 9, 0.72)'
              : (l.isMemoryLink ? 'rgba(74, 56, 38, 0.48)' : 'rgba(154, 52, 18, 0.68)'))
            : (l.isProjectLink
              ? 'rgba(255, 227, 148, 0.34)'
              : (l.isMemoryLink ? 'rgba(235, 222, 198, 0.22)' : 'rgba(255, 224, 140, 0.32)'));
          lineWidth = l.isProjectLink ? 0.95 : (l.isMemoryLink ? 0.72 : 1.1);
        } else {
          strokeStyle = isLight ? 'rgba(92, 74, 52, 0.08)' : 'rgba(235, 222, 198, 0.025)';
          lineWidth = 0.45;
        }
      } else if (hoveredNode) {
        if (isLinkHot) {
          strokeStyle = isLight
            ? (l.isProjectLink
              ? 'rgba(180, 83, 9, 0.80)'
              : (l.isMemoryLink ? 'rgba(74, 56, 38, 0.55)' : 'rgba(15, 118, 110, 0.75)'))
            : (l.isProjectLink
              ? 'rgba(255, 227, 148, 0.42)'
              : (l.isMemoryLink ? 'rgba(235, 222, 198, 0.30)' : 'rgba(110, 226, 216, 0.42)'));
          lineWidth = l.isProjectLink ? 1.0 : (l.isMemoryLink ? 0.75 : 1.15);
        } else {
          strokeStyle = isLight ? 'rgba(92, 74, 52, 0.10)' : 'rgba(235, 222, 198, 0.04)';
          lineWidth = 0.45;
        }
      }

      ctx.save();
      ctx.strokeStyle = strokeStyle;
      ctx.lineWidth = lineWidth;
      if (i % 4 === 1 && !isLinkHot) {
        ctx.setLineDash([4, 4]);
      }
      ctx.beginPath();
      ctx.moveTo(src._proj.x, src._proj.y);
      ctx.quadraticCurveTo(ctrlP.x, ctrlP.y, tgt._proj.x, tgt._proj.y);
      ctx.stroke();
      ctx.restore();
    }

    // 9. Impulsos Sinápticos (Potenciais de Ação viajando pelos axônios curvados)
    for (let i = 0; i < impulses.length; i++) {
      const imp = impulses[i];
      const src = typeof imp.link.source === 'object' ? imp.link.source : nodeMap.get(imp.link.source);
      const tgt = typeof imp.link.target === 'object' ? imp.link.target : nodeMap.get(imp.link.target);
      if (!src || !tgt || !imp.link._ctrl3D) continue;

      if (autoRotationActive) {
        const prev = imp.progress;
        imp.progress = (imp.progress + imp.speed * 16.6) % 1;
        if (imp.progress < prev) imp.firedThisCycle = false;
      }

      const isLinkHot = (hoveredLink === imp.link) || (selectedLink === imp.link) || highlightLinks.has(imp.link);
      if ((isFocused || isCategoryActive) && !isLinkHot) continue;

      const a = imp.reverse ? tgt : src;
      const b = imp.reverse ? src : tgt;
      const c = imp.link._ctrl3D;

      // Ao chegar no neurônio destino, dispara o brilho sináptico nele!
      if (autoRotationActive && imp.progress > 0.93 && !imp.firedThisCycle) {
        imp.firedThisCycle = true;
        b._fireBoost = Math.min(1.0, (b._fireBoost || 0) + 0.75);
      }

      const tHead = imp.progress;
      const tTail = Math.max(0, imp.progress - imp.tailFrac);
      const tMid = (tHead + tTail) * 0.5;

      const head3D = evalQuadBezier3D(a, c, b, tHead);
      const mid3D = evalQuadBezier3D(a, c, b, tMid);
      const tail3D = evalQuadBezier3D(a, c, b, tTail);

      const headP = project3D(head3D.x, head3D.y, head3D.z);
      const midP = project3D(mid3D.x, mid3D.y, mid3D.z);
      const tailP = project3D(tail3D.x, tail3D.y, tail3D.z);
      if (!headP || !midP || !tailP) continue;

      const edgeFade = Math.sin(imp.progress * Math.PI);
      const alpha = (isLinkHot ? 0.95 : 0.78) * Math.min(1, edgeFade * 2.3);
      const w = (isLinkHot ? imp.width * 1.2 : imp.width) * Math.max(0.55, Math.min(1.35, headP.scale));

      const grad = ctx.createLinearGradient(tailP.x, tailP.y, headP.x, headP.y);
      const impCore = isLight ? '#9a3412' : '#fffdf4';
      const impBase = isLight ? '#b45309' : imp.color;
      grad.addColorStop(0.0, hexToRgba(impBase, 0));
      grad.addColorStop(0.55, hexToRgba(impBase, alpha * 0.78));
      grad.addColorStop(1.0, hexToRgba(impCore, alpha));

      ctx.save();
      ctx.strokeStyle = grad;
      ctx.lineWidth = isLight ? w * 1.15 : w;
      ctx.lineCap = 'round';
      ctx.beginPath();
      ctx.moveTo(tailP.x, tailP.y);
      ctx.quadraticCurveTo(midP.x, midP.y, headP.x, headP.y);
      ctx.stroke();

      const headGlow = ctx.createRadialGradient(headP.x, headP.y, 0, headP.x, headP.y, w * 1.45);
      headGlow.addColorStop(0, hexToRgba(impCore, alpha));
      headGlow.addColorStop(0.5, hexToRgba(impBase, alpha * 0.55));
      headGlow.addColorStop(1, hexToRgba(impBase, 0));
      ctx.fillStyle = headGlow;
      ctx.beginPath();
      ctx.arc(headP.x, headP.y, w * 1.45, 0, Math.PI * 2);
      ctx.fill();
      ctx.restore();
    }

    // 10. Ondas de atividade sináptica
    for (let i = shockwaves.length - 1; i >= 0; i--) {
      const sw = shockwaves[i];
      const p = (now - sw.start) / sw.duration;
      if (p >= 1) {
        shockwaves.splice(i, 1);
        continue;
      }
      const sp = project3D(sw.x, sw.y, sw.z || 0);
      if (!sp) continue;
      const radius = (10 + Math.pow(p, 0.7) * sw.maxRadius) * sp.scale;
      const alpha = Math.sin(p * Math.PI) * (1 - p) * 0.68;
      ctx.save();
      ctx.strokeStyle = hexToRgba(sw.color, alpha);
      ctx.lineWidth = 1.4 * (1 - p * 0.5);
      ctx.beginPath();
      ctx.arc(sp.x, sp.y, radius, 0, Math.PI * 2);
      ctx.stroke();
      ctx.restore();
    }

    // 11. Neurônios ordenados por profundidade Z + Rótulos de Atlas Anatômico
    const drawQueue = [];
    const placedLabelBoxes = [];
    const labelFadeStart = getBaseFitDist() * 1.38;
    const labelFadeEnd = getBaseFitDist() * 1.95;
    const labelZoomAlpha = Math.max(0, Math.min(1, 1 - (cam.dist - labelFadeStart) / (labelFadeEnd - labelFadeStart)));
    for (let i = 0; i < nodes.length; i++) {
      const n = nodes[i];
      if (n._proj) drawQueue.push({ node: n, z: n._proj.z, idx: i });
    }
    drawQueue.sort((a, b) => b.z - a.z);

    for (let q = 0; q < drawQueue.length; q++) {
      const item = drawQueue[q];
      const n = item.node;
      const p = n._proj;
      const isCore = n.id === 'lucy-core';
      const color = getRetroColor(n);
      const isHighlighted = highlightNodes.has(n) || hoveredNode === n || selectedNode === n;
      const isSearchHit = !isSearchActive || searchMatches.has(n);

      const depthCue = Math.max(0.42, Math.min(1.0, p.scale * 1.05));
      let alpha = depthCue;
      if (isFocused) alpha = isHighlighted ? 1.0 : 0.08;
      else if (isCategoryActive) alpha = isHighlighted ? 1.0 : 0.18;
      if (!isSearchHit) alpha = 0.10;

      // Micro-sinapses reais: Projetos (finalizados/ativos) e TODAS as tarefas (concluídas, ativas, backlog)
      if (n.isMemoryNode) {
        const isActiveMem = hoveredNode === n || selectedNode === n;
        const boost = n._fireBoost || 0;
        ctx.save();

        if (n.isProjectNode) {
          // Projeto real: finalizado (dourado com anel contínuo) ou em andamento (âmbar suave com anel tracejado)
          const projR = (n.isProjectDone ? 2.55 : 2.25) * Math.max(0.55, Math.min(1.4, p.scale));
          const rDraw = isActiveMem ? projR * 1.45 : projR;
          const pColor = n.isProjectDone ? '#ffe394' : '#e8b26a';
          ctx.globalAlpha = Math.max(0.08, Math.min(1, alpha * (isActiveMem ? 1.0 : (n.isProjectDone ? 0.92 : 0.84))));

          const hRad = rDraw * ((n.isProjectDone ? 2.6 : 2.1) + boost * 1.2);
          const hg = ctx.createRadialGradient(p.x, p.y, 0, p.x, p.y, hRad);
          hg.addColorStop(0.0, hexToRgba('#fffdf5', 0.90));
          hg.addColorStop(0.38, hexToRgba(pColor, n.isProjectDone ? 0.55 : 0.40));
          hg.addColorStop(1.0, hexToRgba(pColor, 0));
          ctx.fillStyle = hg;
          ctx.beginPath();
          ctx.arc(p.x, p.y, hRad, 0, Math.PI * 2);
          ctx.fill();

          ctx.fillStyle = pColor;
          ctx.beginPath();
          ctx.arc(p.x, p.y, rDraw, 0, Math.PI * 2);
          ctx.fill();

          ctx.save();
          if (!n.isProjectDone) ctx.setLineDash([2, 2]);
          ctx.strokeStyle = hexToRgba(pColor, isActiveMem ? 0.85 : 0.45);
          ctx.lineWidth = 0.75;
          ctx.beginPath();
          ctx.arc(p.x, p.y, rDraw * 1.65, 0, Math.PI * 2);
          ctx.stroke();
          ctx.restore();

          if (labelZoomAlpha > 0.02 || isActiveMem) {
            const mLabel = n._retroLabel || cleanRetroLabel(n.name, n.id);
            ctx.globalAlpha = Math.max(0.08, Math.min(1, alpha * (isActiveMem ? 1.0 : 0.90 * labelZoomAlpha)));
            const projFont = Math.max(3.4, Math.min(30, 2.9 * Math.min(9.0, p.scale)));
            ctx.font = `600 ${projFont}px "JetBrains Mono", monospace`;
            ctx.textAlign = 'center';
            ctx.textBaseline = 'middle';
            ctx.fillStyle = isLight ? 'rgba(252, 247, 236, 0.92)' : 'rgba(10, 8, 7, 0.88)';
            ctx.fillText(mLabel, p.x + 1, p.y - rDraw * 2.35 + 1);
            ctx.fillStyle = isLight ? '#7c3f0e' : pColor;
            ctx.fillText(mLabel, p.x, p.y - rDraw * 2.35);
          }
        } else {
          // Tarefa real: diferenciada por status (done = pontinho sépia/marfim; in_progress/homologacao = pulso vivo; todo/backlog = translúcido)
          const isRunning = n.taskStatus === 'in_progress' || n.taskStatus === 'homologacao';
          const isPending = n.taskStatus === 'todo' || n.taskStatus === 'backlog';
          const pulse = isRunning ? (1 + 0.18 * Math.sin(now * 0.004 + item.idx)) : 1;
          const baseTaskR = isRunning ? 1.55 : (isPending ? 1.05 : 1.30);
          const taskR = baseTaskR * pulse * Math.max(0.55, Math.min(5.5, p.scale));
          const rDraw = isActiveMem ? taskR * 1.85 : taskR;
          const baseTaskAlpha = isRunning ? 0.90 : (isPending ? 0.42 : 0.70);
          ctx.globalAlpha = Math.max(0.06, Math.min(1, alpha * (isActiveMem ? 0.98 : baseTaskAlpha)));

          if (isActiveMem || isRunning || boost > 0.05) {
            const hRad = rDraw * ((isRunning ? 2.2 : 2.4) + boost * 1.2);
            const hCol = isActiveMem ? '#ffe394' : color;
            const hg = ctx.createRadialGradient(p.x, p.y, 0, p.x, p.y, hRad);
            hg.addColorStop(0.0, hexToRgba('#fffdf5', isRunning ? 0.80 : 0.85));
            hg.addColorStop(0.45, hexToRgba(hCol, isRunning ? 0.42 : 0.40));
            hg.addColorStop(1.0, hexToRgba(hCol, 0));
            ctx.fillStyle = hg;
            ctx.beginPath();
            ctx.arc(p.x, p.y, hRad, 0, Math.PI * 2);
            ctx.fill();
          }

          ctx.fillStyle = isActiveMem ? '#ffe394' : color;
          ctx.beginPath();
          ctx.arc(p.x, p.y, rDraw, 0, Math.PI * 2);
          ctx.fill();

          if (isActiveMem) {
            const mLabel = n._retroLabel || cleanRetroLabel(n.name, n.id);
            const taskFont = Math.max(5.2, Math.min(26, 5.2 * Math.min(5.0, p.scale)));
            ctx.font = `600 ${taskFont}px "JetBrains Mono", monospace`;
            ctx.textAlign = 'center';
            ctx.textBaseline = 'middle';
            ctx.fillStyle = isLight ? 'rgba(252, 247, 236, 0.90)' : 'rgba(10, 8, 7, 0.88)';
            ctx.fillText(mLabel, p.x + 1, p.y - rDraw * 2.4 + 1);
            ctx.fillStyle = isLight ? '#241b13' : '#f3ebd8';
            ctx.fillText(mLabel, p.x, p.y - rDraw * 2.4);
          }
        }
        ctx.restore();
        continue;
      }

      const baseR = (isCore ? 3.9 : (SQUAD_IDS.has(n.id) ? 2.0 : (EGM_IDS.has(n.id) ? 1.75 : 1.95))) * Math.max(0.48, Math.min(7.5, p.scale));
      const drawR = (hoveredNode === n || selectedNode === n) ? baseR * 1.28 : baseR;

      drawRetroNeuron(p.x, p.y, drawR, color, alpha, isCore, isHighlighted && (isFocused || hoveredNode === n || isSearchActive), n._fireBoost || 0, now, item.idx * 0.81);

      const isDirectActive = (selectedNode === n || hoveredNode === n);
      if (labelZoomAlpha <= 0.02 && !isDirectActive) continue;

      const label = n._retroLabel || cleanRetroLabel(n.name, n.id);
      const baseLabelAlpha = (isFocused && !isHighlighted) ? 0.10 : (alpha < 0.25 ? 0.20 : Math.min(0.96, depthCue + 0.15));
      const labelAlpha = isDirectActive ? baseLabelAlpha : baseLabelAlpha * labelZoomAlpha;

      ctx.save();
      ctx.globalAlpha = labelAlpha;
      const fontSize = Math.max(3.2, Math.min(30, (isCore ? 3.2 : 2.35) * Math.min(9.0, p.scale)));
      ctx.font = `700 ${fontSize}px "JetBrains Mono", "Space Grotesk", monospace`;
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';

      const labelW = ctx.measureText(label).width + 8;
      const labelH = fontSize + 5;
      const baseOffset = isCore ? -drawR * 2.2 : (p.y < height * 0.5 ? -drawR * 2.0 : drawR * 2.15);
      let labelY = p.y + baseOffset;

      const overlaps = (ly) => placedLabelBoxes.some(b =>
        Math.abs(p.x - b.x) < (labelW + b.w) * 0.5 && Math.abs(ly - b.y) < (labelH + b.h) * 0.5
      );

      if (overlaps(labelY)) {
        const altY = p.y - baseOffset;
        if (!overlaps(altY)) {
          labelY = altY;
        } else {
          for (let step = 1; step <= 4; step++) {
            const down = labelY + step * 12;
            if (!overlaps(down)) { labelY = down; break; }
            const up = labelY - step * 12;
            if (!overlaps(up)) { labelY = up; break; }
          }
        }
      }
      placedLabelBoxes.push({ x: p.x, y: labelY, w: labelW, h: labelH });

      ctx.fillStyle = isLight ? 'rgba(252, 247, 236, 0.92)' : 'rgba(10, 8, 7, 0.88)';
      ctx.fillText(label, p.x + 1, labelY + 1);

      ctx.fillStyle = (selectedNode === n || hoveredNode === n)
        ? (isLight ? '#9a3412' : '#ffe394')
        : (isLight ? '#241b13' : '#f3ebd8');
      ctx.fillText(label, p.x, labelY);

      ctx.strokeStyle = isLight ? hexToRgba('#3d2f22', 0.35) : hexToRgba('#f3ebd8', 0.24);
      ctx.lineWidth = 0.7;
      ctx.beginPath();
      const dir = labelY < p.y ? -1 : 1;
      ctx.moveTo(p.x, p.y + dir * (drawR * 1.15));
      ctx.lineTo(p.x, labelY - dir * (fontSize * 0.65));
      ctx.stroke();
      ctx.restore();
    }

    // 12. Textura de papel vintage + vinheta
    if (grainCanvas) {
      ctx.save();
      ctx.globalAlpha = 0.22;
      const pat = ctx.createPattern(grainCanvas, 'repeat');
      if (pat) {
        ctx.fillStyle = pat;
        ctx.fillRect(0, 0, width, height);
      }
      ctx.restore();
    }

    const vig = ctx.createRadialGradient(
      width * 0.5, height * 0.5, Math.min(width, height) * 0.36,
      width * 0.5, height * 0.5, Math.max(width, height) * 0.76
    );
    vig.addColorStop(0.0, 'rgba(0,0,0,0)');
    vig.addColorStop(1.0, isLight ? 'rgba(120, 96, 68, 0.16)' : 'rgba(6, 5, 4, 0.58)');
    ctx.fillStyle = vig;
    ctx.fillRect(0, 0, width, height);
  }

  function bindEvents() {
    const nodeTooltip = document.getElementById('graph-tooltip');
    const tooltipTitle = document.getElementById('tooltip-title');
    const tooltipSub = document.getElementById('tooltip-sub');
    const linkTooltip = document.getElementById('link-tooltip');

    canvas.addEventListener('contextmenu', e => e.preventDefault());

    function startDrag(clientX, clientY, isPan) {
      isDragging = true;
      dragMoved = false;
      draggedNode = null;
      dragStartX = clientX;
      dragStartY = clientY;
      lastDragX = clientX;
      lastDragY = clientY;
      cam.velX = 0;
      cam.velY = 0;
      camStartTx = cam.targetTx;
      camStartTy = cam.targetTy;

      if (isPan) {
        dragMode = 'pan';
      } else {
        const rect = canvas.getBoundingClientRect();
        const hit = findNodeAt(clientX - rect.left, clientY - rect.top);
        if (hit) {
          dragMode = 'node';
          draggedNode = hit;
          draggedNode._returning = false;
          draggedNode.vx = 0; draggedNode.vy = 0; draggedNode.vz = 0;
        } else {
          dragMode = 'orbit';
        }
      }
      canvas.style.cursor = 'grabbing';
    }

    function zoomAtScreenPoint(sx, sy, targetNewDist) {
      const oldDist = cam.targetDist;
      const newDist = Math.max(28, Math.min(3800, targetNewDist));
      const deltaDist = oldDist - newDist;
      const focal = Math.max(200, getFocalLength());
      const dxScreen = sx - width * 0.445;
      const dyScreen = sy - height * 0.495;
      const shiftCamX = (dxScreen / focal) * deltaDist;
      const shiftCamY = (dyScreen / focal) * deltaDist;

      cam.targetTx += m00 * shiftCamX + m10 * shiftCamY;
      cam.targetTy += m01 * shiftCamX + m11 * shiftCamY;
      cam.targetTz += m02 * shiftCamX + m12 * shiftCamY;

      if (deltaDist < 0) {
        const recenter = 0.88;
        cam.targetTx = DEFAULT_TARGET.x + (cam.targetTx - DEFAULT_TARGET.x) * recenter;
        cam.targetTy = DEFAULT_TARGET.y + (cam.targetTy - DEFAULT_TARGET.y) * recenter;
        cam.targetTz = DEFAULT_TARGET.z + (cam.targetTz - DEFAULT_TARGET.z) * recenter;
      }

      cam.targetTx = Math.max(-650, Math.min(650, cam.targetTx));
      cam.targetTy = Math.max(-650, Math.min(650, cam.targetTy));
      cam.targetTz = Math.max(-650, Math.min(650, cam.targetTz));
      cam.targetDist = newDist;
    }

    function moveDrag(clientX, clientY) {
      const totalDx = clientX - dragStartX;
      const totalDy = clientY - dragStartY;
      const threshold = dragMode === 'node' ? 9 : 4;
      if (!dragMoved && Math.hypot(totalDx, totalDy) > threshold) {
        dragMoved = true;
      }

      const stepDx = clientX - lastDragX;
      const stepDy = clientY - lastDragY;
      lastDragX = clientX;
      lastDragY = clientY;

      if (dragMode === 'node' && draggedNode) {
        if (!dragMoved) return;
        const zDepth = draggedNode._proj ? draggedNode._proj.z : cam.dist;
        const scaleWorld = zDepth / Math.max(200, getFocalLength());
        draggedNode.x += (m00 * stepDx + m10 * stepDy) * scaleWorld;
        draggedNode.y += (m01 * stepDx + m11 * stepDy) * scaleWorld;
        draggedNode.z += (m02 * stepDx + m12 * stepDy) * scaleWorld;
      } else if (dragMode === 'orbit') {
        const rotY = -stepDx * 0.0078;
        const rotX = stepDy * 0.0078;
        applyScreenRotation(rotY, rotX);
        cam.velY = rotY * 0.65;
        cam.velX = rotX * 0.65;
      } else {
        const panFactor = cam.dist / Math.max(300, getFocalLength());
        cam.targetTx = camStartTx - totalDx * panFactor;
        cam.targetTy = camStartTy - totalDy * panFactor;
      }
    }

    function endDrag(clientX, clientY, isPrimaryClick) {
      if (!isDragging) return;
      const releasedNode = draggedNode;
      const wasNodeDrag = (dragMode === 'node' && releasedNode);
      isDragging = false;
      draggedNode = null;
      canvas.style.cursor = 'grab';

      if (wasNodeDrag && dragMoved) {
        releasedNode._returning = true;
        releasedNode._fireBoost = 1.0;
        pulseNode(releasedNode);
        return;
      }

      if (!dragMoved && isPrimaryClick) {
        const rect = canvas.getBoundingClientRect();
        const sx = clientX - rect.left;
        const sy = clientY - rect.top;
        const hitNode = releasedNode || findNodeAt(sx, sy);
        if (hitNode) {
          selectedLink = null;
          hideLinkPanel();
          focusNode(hitNode, true);
        } else {
          const hitLink = findLinkAt(sx, sy);
          if (hitLink) {
            selectLink(hitLink);
          } else {
            clearFocus();
          }
        }
      }
    }

    canvas.addEventListener('mousedown', e => {
      e.preventDefault();
      startDrag(e.clientX, e.clientY, e.button === 2 || e.shiftKey);
    });

    window.addEventListener('mousemove', e => {
      if (isDragging) {
        moveDrag(e.clientX, e.clientY);
        return;
      }
      const rect = canvas.getBoundingClientRect();
      if (e.clientX < rect.left || e.clientX > rect.right || e.clientY < rect.top || e.clientY > rect.bottom) {
        return;
      }
      const sx = e.clientX - rect.left;
      const sy = e.clientY - rect.top;

      const hitNode = findNodeAt(sx, sy);
      hoveredNode = hitNode;

      if (hitNode) {
        hoveredLink = null;
        canvas.style.cursor = 'pointer';
        if (nodeTooltip) nodeTooltip.classList.add('hidden');
        if (!selectedLink && linkTooltip) linkTooltip.classList.add('hidden');
        return;
      }

      if (nodeTooltip) nodeTooltip.classList.add('hidden');

      const hitLink = findLinkAt(sx, sy);
      hoveredLink = hitLink;
      if (hitLink) {
        canvas.style.cursor = 'pointer';
      } else {
        canvas.style.cursor = 'grab';
      }
      if (!selectedLink && linkTooltip) linkTooltip.classList.add('hidden');
    });

    window.addEventListener('mouseup', e => {
      if (isDragging) {
        endDrag(e.clientX, e.clientY, e.button === 0);
      }
    });

    canvas.addEventListener('mouseleave', () => {
      if (!isDragging) {
        hoveredNode = null;
        hoveredLink = null;
        if (nodeTooltip) nodeTooltip.classList.add('hidden');
        if (!selectedLink && linkTooltip) linkTooltip.classList.add('hidden');
      }
    });

    let pinchStartDist = 0;
    let pinchStartCamDist = cam.targetDist;

    canvas.addEventListener('touchstart', e => {
      if (e.touches.length === 1) {
        const t = e.touches[0];
        startDrag(t.clientX, t.clientY, false);
      } else if (e.touches.length === 2) {
        isDragging = false;
        pinchStartDist = Math.hypot(
          e.touches[0].clientX - e.touches[1].clientX,
          e.touches[0].clientY - e.touches[1].clientY
        );
        pinchStartCamDist = cam.targetDist;
      }
    }, { passive: true });

    canvas.addEventListener('touchmove', e => {
      if (e.touches.length === 1 && isDragging) {
        e.preventDefault();
        const t = e.touches[0];
        moveDrag(t.clientX, t.clientY);
      } else if (e.touches.length === 2 && pinchStartDist > 0) {
        e.preventDefault();
        const rect = canvas.getBoundingClientRect();
        const midX = ((e.touches[0].clientX + e.touches[1].clientX) * 0.5) - rect.left;
        const midY = ((e.touches[0].clientY + e.touches[1].clientY) * 0.5) - rect.top;
        const curDist = Math.hypot(
          e.touches[0].clientX - e.touches[1].clientX,
          e.touches[0].clientY - e.touches[1].clientY
        );
        const ratio = pinchStartDist / Math.max(10, curDist);
        zoomAtScreenPoint(midX, midY, pinchStartCamDist * ratio);
      }
    }, { passive: false });

    canvas.addEventListener('touchend', e => {
      if (e.touches.length === 0 && isDragging) {
        const t = e.changedTouches[0];
        endDrag(t ? t.clientX : dragStartX, t ? t.clientY : dragStartY, true);
      }
      if (e.touches.length < 2) pinchStartDist = 0;
    });

    const handleWheel = e => {
      e.preventDefault();
      e.stopPropagation();
      const rect = canvas.getBoundingClientRect();
      const sx = e.clientX - rect.left;
      const sy = e.clientY - rect.top;
      const delta = e.deltaY !== undefined ? e.deltaY : -(e.wheelDelta || 0);
      const factor = delta < 0 ? 0.82 : 1.20;
      zoomAtScreenPoint(sx, sy, cam.targetDist * factor);
    };
    canvas.addEventListener('wheel', handleWheel, { passive: false });
  }

  function rebuildNeighbors() {
    nodes.forEach(n => { n.neighbors = []; n.connectedLinks = []; });
    links.forEach(l => {
      const src = nodeMap.get(typeof l.source === 'object' ? l.source.id : l.source);
      const tgt = nodeMap.get(typeof l.target === 'object' ? l.target.id : l.target);
      if (src && tgt) {
        l.source = src;
        l.target = tgt;
        src.neighbors.push(tgt);
        tgt.neighbors.push(src);
        src.connectedLinks.push(l);
        tgt.connectedLinks.push(l);
      }
    });
  }

  function resize(w, h) {
    if (!canvas || !ctx) return;
    width = Math.max(300, Math.floor(w || (container && container.clientWidth) || 960));
    height = Math.max(300, Math.floor(h || (container && container.clientHeight) || 640));
    dpr = Math.min(window.devicePixelRatio || 1, 2);
    canvas.width = Math.floor(width * dpr);
    canvas.height = Math.floor(height * dpr);
    canvas.style.width = `${width}px`;
    canvas.style.height = `${height}px`;
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

    if (!selectedNode) {
      cam.targetDist = getBaseFitDist();
    }
  }

  async function init(containerEl) {
    container = containerEl;
    if (!container) return;

    try {
      const res = await fetch('/api/graph');
      if (res.ok) {
        const data = await res.json();
        if (data && data.nodes && data.nodes.length > 0) {
          nodes = data.nodes.map(n => ({
            id: n.id,
            name: n.label || n.id,
            status: n.status || 'running',
            image: n.image || '-',
            cpu: n.cpu || '0.5%',
            mem: n.memory || '24.0 MB',
            val: n.size || 16,
            color: RETRO_NEURON_COLORS[n.id] || n.color || '#68dfd4',
            isAgent: n.type === 'agent' || n.group === 'core' || n.group === 'squad' || n.group === 'egm',
            activity: n.current_activity || n.summary || '',
            description: n.description || ''
          }));
          links = (data.edges || []).map(e => ({
            source: e.source,
            target: e.target,
            name: e.label || 'Sinapse',
            rps: 35
          }));
        }
      }
    } catch (_) {}

    if (!nodes || nodes.length === 0) {
      nodes = window.JambuTopology.INITIAL_NODES.map(n => ({ ...n }));
      links = window.JambuTopology.INITIAL_LINKS.map(l => ({ ...l }));
    }

    nodes.forEach((n, idx) => {
      if (BRAIN_LAYOUT_3D[n.id]) {
        const pos = BRAIN_LAYOUT_3D[n.id];
        n.x = pos.x; n.y = pos.y; n.z = pos.z;
      } else {
        const side = (idx % 2 === 0) ? -1 : 1;
        const a = (idx / Math.max(1, nodes.length)) * Math.PI * 2;
        n.x = side * (95 + Math.abs(Math.cos(a)) * 85);
        n.y = Math.sin(a) * 90;
        n.z = Math.cos(a * 1.5) * 110;
      }
      if (n.id === 'lucy-core') {
        n.name = n.name || '🧠 Lucy Core (Jambu Core)';
      }
      n.homeX = n.x; n.homeY = n.y; n.homeZ = n.z;
      n.vx = 0; n.vy = 0; n.vz = 0;
      n._returning = false;
      n._fireBoost = 0;
      n.color = getRetroColor(n);
      n._retroLabel = cleanRetroLabel(n.name, n.id);
    });

    nodeMap = new Map(nodes.map(n => [n.id, n]));
    rebuildNeighbors();

    container.innerHTML = '';
    canvas = document.createElement('canvas');
    canvas.className = 'block w-full h-full';
    container.appendChild(canvas);
    ctx = canvas.getContext('2d');

    grainCanvas = buildPaperGrainTexture();
    buildBrainAnatomy();
    buildImpulses();
    bindEvents();

    // Sincroniza micro-sinapses de tarefas concluídas e projetos finalizados (e atualiza a cada 15s)
    syncCompletedTaskSynapses(false);
    if (!window._jambuTaskSynapseTimer) {
      window._jambuTaskSynapseTimer = setInterval(() => syncCompletedTaskSynapses(true), 15000);
    }

    resize(container.clientWidth || 960, container.clientHeight || 640);
    cam.dist = getBaseFitDist();
    cam.targetDist = cam.dist;

    if (window.ResizeObserver) {
      const ro = new ResizeObserver(entries => {
        for (const entry of entries) {
          const cr = entry.contentRect;
          if (cr.width > 0 && cr.height > 0) {
            resize(cr.width, cr.height);
          }
        }
      });
      ro.observe(container);
    }

    if (rafId) cancelAnimationFrame(rafId);
    rafId = requestAnimationFrame(render);
  }

  function pulseNode(node) {
    if (!node) return;
    const target = (node.id && nodeMap.has(node.id)) ? nodeMap.get(node.id) : node;
    if (!target) return;
    target._fireBoost = 1.0;
    shockwaves.push({
      x: target.x,
      y: target.y,
      z: target.z || 0,
      color: getRetroColor(target),
      start: performance.now(),
      duration: 1500,
      maxRadius: target.id === 'lucy-core' ? 130 : 88
    });
  }

  function focusNode(node, openDrawer = false) {
    if (!node) return;
    const targetNode = (node.id && nodeMap.has(node.id)) ? nodeMap.get(node.id) : node;
    selectedLink = null;
    hideLinkPanel();
    selectedNode = targetNode;
    currentCategoryFilter = 'all';
    highlightNodes.clear();
    highlightLinks.clear();
    highlightNodes.add(targetNode);
    if (Array.isArray(targetNode.neighbors)) targetNode.neighbors.forEach(n => highlightNodes.add(n));
    if (Array.isArray(targetNode.connectedLinks)) targetNode.connectedLinks.forEach(l => highlightLinks.add(l));

    pulseNode(targetNode);

    const panel = document.getElementById('graph-node-panel');
    const isPanelAlreadyOpen = panel && !panel.classList.contains('hidden') && !panel.classList.contains('opacity-0');

    if (openDrawer || isPanelAlreadyOpen) {
      try {
        if (typeof window.openGraphDrawer === 'function') window.openGraphDrawer(targetNode, isPanelAlreadyOpen);
        if (window.JambuUI && typeof window.JambuUI.openDrawer === 'function') window.JambuUI.openDrawer(targetNode);
      } catch (e) {
        console.warn('[Jambu Graph] Erro ao abrir drawer do neurônio:', e);
      }
    }

    const isMobile = (window.innerWidth <= 768) || ('ontouchstart' in window);
    const isDockedSide = window.innerWidth >= 1024;
    const isCore = targetNode.id === 'lucy-core';
    const offsetScreenX = (isMobile || isDockedSide) ? 0 : 95;
    const offsetScreenY = isMobile ? 45 : 0;
    cam.targetTx = targetNode.x + m00 * offsetScreenX + m10 * offsetScreenY;
    cam.targetTy = targetNode.y + m01 * offsetScreenX + m11 * offsetScreenY;
    cam.targetTz = (targetNode.z || 0) + m02 * offsetScreenX + m12 * offsetScreenY;
    cam.targetDist = isMobile ? (isCore ? 400 : 340) : (isCore ? 360 : 285);
  }

  function focusNodeById(id, openDrawer = true) {
    const target = nodeMap.get(id);
    if (target) focusNode(target, openDrawer);
  }

  function setCategoryFilter(group) {
    currentCategoryFilter = group || 'all';
    selectedNode = null;
    selectedLink = null;
    hideLinkPanel();
    highlightNodes.clear();
    highlightLinks.clear();

    if (currentCategoryFilter === 'all') {
      cam.targetTx = 0; cam.targetTy = 0; cam.targetTz = 0;
      cam.targetDist = getBaseFitDist();
      return;
    }

    nodes.forEach(n => {
      if (isNodeInCategory(n, currentCategoryFilter)) {
        highlightNodes.add(n);
        pulseNode(n);
      }
    });

    links.forEach(l => {
      if (isLinkInCategory(l, currentCategoryFilter)) {
        highlightLinks.add(l);
      }
    });

    cam.targetTx = 0; cam.targetTy = 0; cam.targetTz = 0;
    cam.targetDist = getBaseFitDist();
  }

  let isClearingFocus = false;
  function clearFocus() {
    if (isClearingFocus) return;
    isClearingFocus = true;
    try {
      selectedNode = null;
      selectedLink = null;
      hideLinkPanel();
      highlightNodes.clear();
      highlightLinks.clear();
      searchMatches.clear();
      isSearchActive = false;

      if (typeof window.closeGraphDrawer === 'function') window.closeGraphDrawer();
      if (typeof window.closeGraphNodePanel === 'function') {
        window.closeGraphNodePanel(false);
      } else {
        const panel = document.getElementById('graph-node-panel');
        if (panel) {
          panel.classList.add('opacity-0', 'translate-x-4');
          setTimeout(() => panel.classList.add('hidden'), 250);
        }
      }
      if (window.JambuUI && typeof window.JambuUI.closeDrawer === 'function') {
        window.JambuUI.closeDrawer();
      }

      const searchInput = document.getElementById('graph-search') || document.getElementById('search-input');
      if (searchInput && searchInput.value) searchInput.value = '';

      cam.targetTx = DEFAULT_TARGET.x; cam.targetTy = DEFAULT_TARGET.y; cam.targetTz = DEFAULT_TARGET.z;
      cam.tx = DEFAULT_TARGET.x; cam.ty = DEFAULT_TARGET.y; cam.tz = DEFAULT_TARGET.z;
      cam.qx = DEFAULT_QUAT.qx; cam.qy = DEFAULT_QUAT.qy; cam.qz = DEFAULT_QUAT.qz; cam.qw = DEFAULT_QUAT.qw;
      cam.velX = 0; cam.velY = 0;
      cam.targetDist = getBaseFitDist();
      currentCategoryFilter = 'all';
      const coreNode = nodeMap.get('lucy-core');
      if (coreNode) pulseNode(coreNode);
    } finally {
      isClearingFocus = false;
    }
  }

  function highlightSearch(query) {
    const q = (query || '').trim().toLowerCase();
    searchMatches.clear();
    if (!q) {
      isSearchActive = false;
      return;
    }
    isSearchActive = true;
    nodes.forEach(n => {
      const matchName = n.name && n.name.toLowerCase().includes(q);
      const matchId = n.id && n.id.toLowerCase().includes(q);
      const matchRetro = n._retroLabel && n._retroLabel.toLowerCase().includes(q);
      if (matchName || matchId || matchRetro) {
        searchMatches.add(n);
      }
    });
  }

  function togglePhysics() {
    autoRotationActive = !autoRotationActive;
    return autoRotationActive;
  }

  function spawnStellarNode(customData) {
    if (!customData || !customData.id) return;
    const existing = nodes.find(n => n.id === customData.id || n.name === customData.name);
    if (existing) return;

    const side = Math.random() < 0.5 ? -1 : 1;
    const a = Math.random() * Math.PI * 2;
    const x = side * (95 + Math.random() * 85);
    const y = (Math.random() - 0.5) * 140;
    const z = Math.cos(a) * 110;

    const newNode = {
      id: customData.id,
      name: customData.name || customData.id,
      status: customData.status || 'running',
      image: customData.image || 'docker.jambu.io/service:latest',
      cpu: '0.0%',
      mem: '0.0 MB',
      val: 12,
      x, y, z,
      homeX: x, homeY: y, homeZ: z,
      vx: 0, vy: 0, vz: 0,
      _returning: false,
      _fireBoost: 1.0,
      color: RETRO_NEURON_COLORS[customData.id] || '#68dfd4',
      _retroLabel: cleanRetroLabel(customData.name, customData.id),
      neighbors: [],
      connectedLinks: []
    };

    const targetRef = nodeMap.get('lucy-core') || nodes[0];
    const newLink = {
      source: targetRef.id,
      target: newNode.id,
      name: customData.protocol || 'Docker Stream',
      rps: customData.rps || 25
    };

    nodes.push(newNode);
    nodeMap.set(newNode.id, newNode);
    links.push(newLink);
    rebuildNeighbors();
    buildImpulses();
    pulseNode(newNode);
  }

  const graphCompatAdapter = {
    cameraPosition(pos) {
      if (!pos) {
        return { x: cam.targetTx, y: cam.targetTy, z: cam.targetDist };
      }
      if (typeof pos.z === 'number' && pos.z > 0) {
        cam.targetDist = Math.max(55, Math.min(3800, pos.z));
      }
    },
    width: (w) => resize(w, height),
    height: (h) => resize(width, h)
  };

  function hashStr(str) {
    let h = 2166136261;
    const s = String(str || '');
    for (let i = 0; i < s.length; i++) {
      h ^= s.charCodeAt(i);
      h = Math.imul(h, 16777619);
    }
    return Math.abs(h);
  }

  function resolveTaskParentId(task) {
    const resp = String(task.responsible || '').toLowerCase();
    for (const id of SQUAD_IDS) {
      if (resp.includes(id)) return id;
    }
    const title = String(task.title || '').toLowerCase();
    if (title.includes('docker') || title.includes('swarm') || title.includes('infra') || title.includes('oracle')) return 'sysops';
    if (title.includes('test') || title.includes('qa') || title.includes('playwright')) return 'qa';
    if (title.includes('segur') || title.includes('secops') || title.includes('guardrail') || title.includes('auth')) return 'secops';
    if (title.includes('frontend') || title.includes('ui') || title.includes('kanban') || title.includes('angular')) return 'frontend';
    if (title.includes('backend') || title.includes('go') || title.includes('sql') || title.includes('api')) return 'backend';
    return 'lucy-core';
  }

  async function syncCompletedTaskSynapses(animateNew = false) {
    try {
      const res = await fetch('/api/tasks');
      if (!res.ok) return;
      const data = await res.json();

      const columns = [
        { key: 'done', label: 'Concluída', color: '#d8c7a6', list: Array.isArray(data.done) ? data.done : [] },
        { key: 'in_progress', label: 'Em Andamento', color: '#6ee2d8', list: Array.isArray(data.in_progress) ? data.in_progress : [] },
        { key: 'homologacao', label: 'Homologação', color: '#c59bf0', list: Array.isArray(data.homologacao) ? data.homologacao : [] },
        { key: 'todo', label: 'A Fazer', color: '#9c8e78', list: Array.isArray(data.todo) ? data.todo : [] },
        { key: 'backlog', label: 'Backlog', color: '#8a7d68', list: Array.isArray(data.backlog) ? data.backlog : [] }
      ];

      const allTasks = [];
      const projStats = {};
      columns.forEach(col => {
        col.list.forEach(task => {
          const projName = (task.project || 'Jambu Core').trim() || 'Jambu Core';
          if (!projStats[projName]) projStats[projName] = { done: 0, open: 0 };
          if (col.key === 'done') projStats[projName].done++;
          else projStats[projName].open++;
          allTasks.push({ task, status: col.key, statusLabel: col.label, color: col.color, projName });
        });
      });

      const activeMemIds = new Set();
      let changed = false;
      const coreNode = nodeMap.get('lucy-core') || nodes[0];
      if (!coreNode) return;

      // 1. Nós de Projetos Reais (todos os projetos além do núcleo Jambu Core)
      Object.keys(projStats).forEach(projName => {
        if (projName === 'Jambu Core') return;
        const st = projStats[projName];
        const isDone = st.done > 0 && st.open === 0;
        const projNodeId = 'proj-' + projName.toLowerCase().replace(/[^a-z0-9]+/g, '-');
        activeMemIds.add(projNodeId);

        const existing = nodeMap.get(projNodeId);
        const activityText = isDone
          ? `${st.done} tarefas concluídas (100% finalizado)`
          : `${st.done} concluídas · ${st.open} em andamento/fila`;

        if (existing) {
          if (existing.isProjectDone !== isDone || existing.activity !== activityText) {
            existing.isProjectDone = isDone;
            existing.activity = activityText;
            existing.color = isDone ? '#ffe394' : '#e8b26a';
            changed = true;
          }
          return;
        }

        const h = hashStr(projNodeId);
        const a1 = ((h % 360) * Math.PI) / 180;
        const a2 = (((h >> 8) % 130 - 65) * Math.PI) / 180;
        const rad = 64 + (h % 34);
        const x = coreNode.x + Math.cos(a1) * Math.cos(a2) * rad;
        const y = coreNode.y + Math.sin(a2) * rad;
        const z = (coreNode.z || 0) + Math.sin(a1) * Math.cos(a2) * rad;

        const pNode = {
          id: projNodeId,
          name: projName,
          project: projName,
          status: isDone ? 'completed' : 'active',
          isMemoryNode: true,
          isProjectNode: true,
          isProjectDone: isDone,
          activity: activityText,
          x, y, z, homeX: x, homeY: y, homeZ: z,
          vx: 0, vy: 0, vz: 0,
          _returning: false,
          _fireBoost: animateNew ? 1.0 : 0,
          color: isDone ? '#ffe394' : '#e8b26a',
          _retroLabel: projName.toUpperCase(),
          neighbors: [],
          connectedLinks: []
        };
        nodes.push(pNode);
        nodeMap.set(pNode.id, pNode);
        links.push({
          source: coreNode.id,
          target: pNode.id,
          name: isDone ? 'Projeto Finalizado' : 'Projeto Ativo',
          rps: st.done + st.open,
          isMemoryLink: true,
          isProjectLink: true,
          isProjectDoneLink: isDone
        });
        if (animateNew) pulseNode(pNode);
        changed = true;
      });

      // 2. TODAS as Tarefas Reais -> conectadas ao seu Projeto (ou Jambu Core) + Agente responsável
      allTasks.forEach(({ task, status, statusLabel, color, projName }) => {
        const memId = 'task-' + (task.id || hashStr(task.title));
        activeMemIds.add(memId);

        const projNodeId = projName === 'Jambu Core'
          ? 'lucy-core'
          : 'proj-' + projName.toLowerCase().replace(/[^a-z0-9]+/g, '-');
        const parent = nodeMap.get(projNodeId) || coreNode;
        const agentId = resolveTaskParentId(task);
        const agentNode = (agentId && agentId !== 'lucy-core' && agentId !== parent.id) ? nodeMap.get(agentId) : null;
        const isActiveTask = status === 'in_progress' || status === 'homologacao';

        const existing = nodeMap.get(memId);
        if (existing) {
          if (existing.taskStatus !== status || existing.name !== (task.title || task.id)) {
            existing.taskStatus = status;
            existing.status = status;
            existing.color = color;
            existing.name = task.title || task.id;
            existing.activity = `[${statusLabel}] ${task.context || 'Tarefa registrada no Jambu Core.'}`;
            if (animateNew) pulseNode(existing);
            changed = true;
          }
          return;
        }

        const h = hashStr(memId);
        const a1 = ((h % 360) * Math.PI) / 180;
        const a2 = (((h >> 7) % 140 - 70) * Math.PI) / 180;
        const rad = (parent.id === 'lucy-core' ? 42 : 24) + (h % 30);
        const x = parent.x + Math.cos(a1) * Math.cos(a2) * rad;
        const y = parent.y + Math.sin(a2) * rad;
        const z = (parent.z || 0) + Math.sin(a1) * Math.cos(a2) * rad;

        const mNode = {
          id: memId,
          taskId: task.id,
          taskStatus: status,
          name: task.title || task.id,
          project: projName,
          status: status,
          isMemoryNode: true,
          isProjectNode: false,
          isProjectDone: false,
          activity: `[${statusLabel}] ${task.context || 'Tarefa registrada no Jambu Core.'}`,
          x, y, z, homeX: x, homeY: y, homeZ: z,
          vx: 0, vy: 0, vz: 0,
          _returning: false,
          _fireBoost: animateNew ? 1.0 : 0,
          color,
          _retroLabel: (task.id || 'TASK').toUpperCase(),
          neighbors: [],
          connectedLinks: []
        };
        nodes.push(mNode);
        nodeMap.set(mNode.id, mNode);

        // Fibra principal: Tarefa <-> Projeto
        links.push({
          source: parent.id,
          target: mNode.id,
          name: `${statusLabel} · ${projName}`,
          rps: 1,
          isMemoryLink: true,
          isActiveTaskLink: isActiveTask
        });

        // Fibra secundária coerente: Tarefa <-> Agente responsável (quando especialista do Squad)
        if (agentNode) {
          links.push({
            source: agentNode.id,
            target: mNode.id,
            name: `Responsável · ${agentNode.name || agentNode.id}`,
            rps: 1,
            isMemoryLink: true,
            isActiveTaskLink: isActiveTask
          });
        }

        if (animateNew) {
          pulseNode(mNode);
          pulseNode(parent);
        }
        changed = true;
      });

      // 3. Remove nós de memória órfãos (tarefas excluídas ou descontinuadas)
      for (let i = nodes.length - 1; i >= 0; i--) {
        if (nodes[i].isMemoryNode && !activeMemIds.has(nodes[i].id)) {
          const deadId = nodes[i].id;
          nodeMap.delete(deadId);
          nodes.splice(i, 1);
          for (let j = links.length - 1; j >= 0; j--) {
            const sId = typeof links[j].source === 'object' ? links[j].source.id : links[j].source;
            const tId = typeof links[j].target === 'object' ? links[j].target.id : links[j].target;
            if (sId === deadId || tId === deadId) links.splice(j, 1);
          }
          changed = true;
        }
      }

      if (changed) {
        rebuildNeighbors();
        buildImpulses();
      }

      // Atualiza contadores de Projetos e Tarefas na barra de filtros e no painel lateral
      const projTotal = nodes.filter(n => n.isProjectNode).length;
      const taskTotal = nodes.filter(n => n.isMemoryNode && !n.isProjectNode).length;
      const projCountEl = document.getElementById('gcount-project');
      const taskCountEl = document.getElementById('gcount-task');
      if (projCountEl) projCountEl.textContent = String(projTotal);
      if (taskCountEl) taskCountEl.textContent = String(taskTotal);
      const idleProjEl = document.getElementById('gnp-idle-projects');
      const idleTaskEl = document.getElementById('gnp-idle-tasks');
      if (idleProjEl) idleProjEl.textContent = String(projTotal);
      if (idleTaskEl) idleTaskEl.textContent = String(taskTotal);
    } catch (_) {
      // Silencioso em modo visitante privado ou offline
    }
  }

  return {
    init,
    getInstance: () => graphCompatAdapter,
    getNodes: () => nodes.filter(n => !n.isMemoryNode),
    getAllNodes: () => nodes,
    getLinks: () => links,
    getSelectedNode: () => selectedNode,
    focusNode,
    focusNodeById,
    clearFocus,
    centerView: () => clearFocus(),
    getCosmicCenterCamera,
    setCategoryFilter,
    highlightSearch,
    pulseNode,
    togglePhysics,
    isRotating: () => autoRotationActive,
    spawnStellarNode,
    syncCompletedTasks: () => syncCompletedTaskSynapses(true),
    resize
  };
})();
