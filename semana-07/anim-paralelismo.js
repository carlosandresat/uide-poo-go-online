/* Animación · Concurrencia frente a paralelismo
   Tres tareas A, B y C. Cada una: 2 unidades de cálculo, 3 de espera (como esperar la red) y 1 de cálculo.
   Las unidades son ilustrativas (u); lo que importa es la comparación. Calendarios verificados con una
   simulación en Python (cola FIFO, sin expropiación):
     1. Una tras otra, 1 núcleo: A 0–6, B 6–12, C 12–18 → 18 u (el núcleo queda ocioso en cada espera).
     2. Concurrente, 1 núcleo: A cálculo 0–2, espera 2–5, lista sin núcleo 5–6, cálculo 6–7; B 2–4, 4–7, 7–8;
        C 4–6, 6–9, 9–10 → 10 u.
     3. Paralelo, 3 núcleos: cada tarea en su núcleo, 0–2, 2–5, 5–6 → 6 u.
   Solo cálculo (3 tareas de 3 u):
     4. Concurrente, 1 núcleo, turnos de 1 u: A B C A B C A B C → 9 u, igual que una tras otra.
     5. Paralelo, 3 núcleos → 3 u.
   Medido en Go con ejemplos/atomicos/c14-concurrencia-vs-paralelismo (4 núcleos): 4 esperas de 0,5 s tardan
   0,5 s con 1 núcleo o con 4; 4 cálculos tardan ~2,0 s con 1 núcleo y ~0,9 s con 4.
   En modo lectura se dibuja el último paso (resumen). */
(function () {
  'use strict';
  const NS = 'http://www.w3.org/2000/svg';
  const fig = document.getElementById('anim-paralelismo');
  if (!fig) return;
  const diapositiva = fig.closest('.diapositiva');

  function nodo(etiqueta, atributos, padre, texto) {
    const e = document.createElementNS(NS, etiqueta);
    for (const k in atributos) e.setAttribute(k, atributos[k]);
    if (texto !== undefined) e.textContent = texto;
    if (padre) padre.appendChild(e);
    return e;
  }

  const svg = nodo('svg', { viewBox: '0 0 1000 470', role: 'img',
    'aria-label': 'Tres tareas con cálculo y espera. Una tras otra en un núcleo tardan 18 unidades; concurrentes en un núcleo, 10, porque mientras una espera avanza otra; en paralelo en tres núcleos, 6. Si solo hay cálculo, alternar en un núcleo no acelera (9 unidades) y el paralelismo sí (3).' });
  svg.style.cssText = 'width:100%;height:auto;max-height:calc(var(--u) * 62);display:block;font-family:var(--f-texto);font-variant-ligatures:none';
  fig.prepend(svg);

  const estilo = {
    carril: 'fill:var(--superficie);stroke:var(--regla);stroke-width:2',
    nombre: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:22px;font-weight:700',
    cpu: 'fill:var(--caja-diagrama)',
    textoCpu: 'fill:var(--texto-caja-diagrama);font-family:var(--f-codigo);font-size:15px;font-weight:700',
    espera: 'fill:none;stroke:var(--tinta-suave);stroke-width:3;stroke-dasharray:7 5',
    lista: 'fill:var(--acento);opacity:0.35',
    eje: 'fill:var(--tinta-suave);font-size:15px',
    total: 'stroke:var(--acento);stroke-width:4',
    textoTotal: 'fill:var(--acento);font-size:19px;font-weight:800',
    panel: 'fill:var(--superficie);stroke:var(--regla);stroke-width:2',
    fila: 'fill:var(--tinta);font-size:16px',
    filaActiva: 'fill:var(--tinta);font-size:16px;font-weight:800',
    nota: 'fill:var(--tinta);font-size:21px;font-weight:700',
    nota2: 'fill:var(--tinta-suave);font-size:18px',
    leyenda: 'fill:var(--tinta-suave);font-size:15px',
  };

  // Título del escenario
  nodo('rect', { x: 0, y: 0, width: 1000, height: 50, rx: 8, style: 'fill:var(--codigo-fondo)' }, svg);
  const titulo = nodo('text', { x: 20, y: 34, style: 'fill:var(--codigo-texto);font-size:22px;font-weight:700' }, svg, '');

  // Carriles A, B, C · eje de 0 a 18 u
  const X0 = 70, X1 = 690, U = (X1 - X0) / 18;
  const x = (t) => X0 + t * U;
  const yCarril = (i) => 82 + i * 62;
  ['A', 'B', 'C'].forEach((n, i) => {
    nodo('rect', { x: X0, y: yCarril(i), width: X1 - X0, height: 44, rx: 6, style: estilo.carril }, svg);
    nodo('text', { x: X0 - 14, y: yCarril(i) + 30, 'text-anchor': 'end', style: estilo.nombre }, svg, n);
  });
  for (let t = 0; t <= 18; t += 3) {
    nodo('text', { x: x(t), y: yCarril(2) + 68, 'text-anchor': 'middle', style: estilo.eje }, svg, String(t));
  }
  nodo('text', { x: X1, y: yCarril(2) + 90, 'text-anchor': 'end', style: estilo.eje }, svg, 'tiempo (unidades) →');

  // Leyenda
  const ley = nodo('g', {}, svg);
  nodo('rect', { x: X0, y: 306, width: 26, height: 16, rx: 3, style: estilo.cpu }, ley);
  nodo('text', { x: X0 + 34, y: 320, style: estilo.leyenda }, ley, 'calcula en un núcleo (n1, n2, n3)');
  nodo('rect', { x: X0 + 290, y: 306, width: 26, height: 16, rx: 3, style: estilo.espera }, ley);
  nodo('text', { x: X0 + 324, y: 320, style: estilo.leyenda }, ley, 'espera la red');
  nodo('rect', { x: X0 + 450, y: 306, width: 26, height: 16, rx: 3, style: estilo.lista }, ley);
  nodo('text', { x: X0 + 484, y: 320, style: estilo.leyenda }, ley, 'lista, sin núcleo');

  // Panel de totales
  nodo('rect', { x: 712, y: 70, width: 280, height: 260, rx: 8, style: estilo.panel }, svg);
  nodo('text', { x: 852, y: 98, 'text-anchor': 'middle', style: 'fill:var(--tinta);font-size:18px;font-weight:800' }, svg, 'Tiempo total');
  const FILAS = [
    ['Una tras otra', '18 u'], ['Concurrente, 1 núcleo', '10 u'], ['Paralelo, 3 núcleos', '6 u'],
    ['Solo cálculo, 1 núcleo', '9 u'], ['Solo cálculo, 3 núcleos', '3 u'],
  ];
  const filas = FILAS.map(([a, b], i) => {
    const g = nodo('g', {}, svg);
    nodo('text', { x: 724, y: 136 + i * 42, style: estilo.fila }, g, a);
    nodo('text', { x: 980, y: 136 + i * 42, 'text-anchor': 'end', style: estilo.fila }, g, b);
    return g;
  });

  const capa = nodo('g', {}, svg);
  const nota = nodo('text', { x: 500, y: 400, 'text-anchor': 'middle', style: estilo.nota }, svg, '');
  const nota2 = nodo('text', { x: 500, y: 436, 'text-anchor': 'middle', style: estilo.nota2 }, svg, '');

  // Segmentos: [tarea 0–2, desde, hasta, tipo 'c' cálculo | 'e' espera | 'l' lista, núcleo]
  const CON_ESPERA = {
    seq: [[0, 0, 2, 'c', 1], [0, 2, 5, 'e'], [0, 5, 6, 'c', 1], [1, 6, 8, 'c', 1], [1, 8, 11, 'e'], [1, 11, 12, 'c', 1], [2, 12, 14, 'c', 1], [2, 14, 17, 'e'], [2, 17, 18, 'c', 1]],
    conc: [[0, 0, 2, 'c', 1], [0, 2, 5, 'e'], [0, 5, 6, 'l'], [0, 6, 7, 'c', 1], [1, 2, 4, 'c', 1], [1, 4, 7, 'e'], [1, 7, 8, 'c', 1], [2, 4, 6, 'c', 1], [2, 6, 9, 'e'], [2, 9, 10, 'c', 1]],
    par: [[0, 0, 2, 'c', 1], [0, 2, 5, 'e'], [0, 5, 6, 'c', 1], [1, 0, 2, 'c', 2], [1, 2, 5, 'e'], [1, 5, 6, 'c', 2], [2, 0, 2, 'c', 3], [2, 2, 5, 'e'], [2, 5, 6, 'c', 3]],
  };
  const turnos = [];
  for (let k = 0; k < 9; k++) turnos.push([k % 3, k, k + 1, 'c', 1]);
  const SOLO_CALCULO = { conc: turnos, par: [[0, 0, 3, 'c', 1], [1, 0, 3, 'c', 2], [2, 0, 3, 'c', 3]] };

  const ESTADOS = [
    { t: 'Tres tareas: cada una calcula 2 u, espera la red 3 u y calcula 1 u', seg: [], hasta: -1,
      n: ['¿Cuánto tardan las tres? Depende de cómo se ejecuten.', 'Avanza para comparar.'] },
    { t: 'Una tras otra · 1 núcleo', seg: CON_ESPERA.seq, fin: 18, hasta: 0,
      n: ['Secuencial: mientras A espera la red, el núcleo no hace nada.', 'Total: 18 u.'] },
    { t: 'Concurrente · 1 núcleo que alterna', seg: CON_ESPERA.conc, fin: 10, hasta: 1,
      n: ['Concurrencia: varias tareas en curso. Mientras A espera, el núcleo avanza B.', 'Mismo núcleo, 10 u en lugar de 18. No hace falta hardware extra.'] },
    { t: 'Paralelo · 3 núcleos', seg: CON_ESPERA.par, fin: 6, hasta: 2,
      n: ['Paralelismo: a la vez de verdad, cada tarea en su núcleo.', 'Total: 6 u. Sí necesita varios núcleos.'] },
    { t: 'Solo cálculo (3 u cada una) · 1 núcleo que alterna', seg: SOLO_CALCULO.conc, fin: 9, hasta: 3,
      n: ['Sin esperas, alternar no acelera: 9 u, igual que una tras otra.', 'El núcleo nunca estuvo ocioso: no había huecos que aprovechar.'] },
    { t: 'Solo cálculo · 3 núcleos', seg: SOLO_CALCULO.par, fin: 3, hasta: 4,
      n: ['Para acelerar cálculo hace falta paralelismo: 3 u.', 'Medido en Go: ejemplos/atomicos/c14-concurrencia-vs-paralelismo.'] },
    { t: 'Concurrencia ≠ paralelismo', seg: CON_ESPERA.conc, fin: 10, hasta: 4,
      n: ['Concurrencia: cómo organizas el trabajo. Paralelismo: cómo se ejecuta.', 'En Go escribes concurrente con go; el runtime reparte en los núcleos que haya.'] },
  ];

  function segmento([c, t0, t1, tipo, nucleo]) {
    const y = yCarril(c) + 6;
    if (tipo === 'e') {
      nodo('rect', { x: x(t0) + 1, y: y + 2, width: x(t1) - x(t0) - 2, height: 28, rx: 4, style: estilo.espera }, capa);
    } else if (tipo === 'l') {
      nodo('rect', { x: x(t0) + 1, y, width: x(t1) - x(t0) - 2, height: 32, rx: 4, style: estilo.lista }, capa);
    } else {
      nodo('rect', { x: x(t0) + 1, y, width: x(t1) - x(t0) - 2, height: 32, rx: 4, style: estilo.cpu }, capa);
      nodo('text', { x: (x(t0) + x(t1)) / 2, y: y + 22, 'text-anchor': 'middle', style: estilo.textoCpu }, capa, 'n' + nucleo);
    }
  }

  function dibujar(paso) {
    const e = ESTADOS[Math.max(0, Math.min(ESTADOS.length - 1, paso))];
    capa.replaceChildren();
    titulo.textContent = e.t;
    e.seg.forEach(segmento);
    if (e.fin) {
      nodo('line', { x1: x(e.fin), y1: yCarril(0) - 8, x2: x(e.fin), y2: yCarril(2) + 50, style: estilo.total }, capa);
      nodo('text', { x: x(e.fin) + (e.fin > 16 ? -6 : 6), y: yCarril(0) - 12, 'text-anchor': e.fin > 16 ? 'end' : 'start', style: estilo.textoTotal }, capa, e.fin + ' u');
    }
    filas.forEach((f, i) => {
      f.style.opacity = i <= e.hasta ? 1 : 0;
      [...f.children].forEach((t) => t.setAttribute('style', i === e.hasta && paso < ESTADOS.length - 1 ? estilo.filaActiva : estilo.fila));
    });
    nota.textContent = e.n[0];
    nota2.textContent = e.n[1];
  }

  diapositiva.addEventListener('paso', (ev) => dibujar(ev.detail.paso));
  dibujar(0);
})();
