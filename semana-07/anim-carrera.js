/* Animación · Por qué visitas++ pierde sumas y cómo lo evita un Mutex
   Dos goroutines, A y B, ejecutan visitas++ sobre la misma variable, que empieza en 5.
   visitas++ son tres operaciones: leer el valor en un registro propio, sumar 1 y escribirlo de vuelta.
   Fase 1 (pasos 1–7): sin protección, las operaciones se intercalan y el resultado queda en 6 en lugar de 7.
   Fase 2 (pasos 8–15): con sync.Mutex, B espera a que A libere el candado y el resultado es 7.
   El intercalado de la fase 1 es uno de los posibles: el planificador decide el orden en cada ejecución
   (por eso ejemplos/carrera da un número distinto cada vez).
   En modo lectura se dibuja el final de la fase 2 y un resumen de la fase 1. */
(function () {
  'use strict';
  const NS = 'http://www.w3.org/2000/svg';
  const fig = document.getElementById('anim-carrera');
  if (!fig) return;
  const diapositiva = fig.closest('.diapositiva');

  function nodo(etiqueta, atributos, padre, texto) {
    const e = document.createElementNS(NS, etiqueta);
    for (const k in atributos) e.setAttribute(k, atributos[k]);
    if (texto !== undefined) e.textContent = texto;
    if (padre) padre.appendChild(e);
    return e;
  }

  const svg = nodo('svg', { viewBox: '0 0 1000 540', role: 'img',
    'aria-label': 'Sin protección, las goroutines A y B leen ambas 5, suman 1 y escriben 6: se pierde una suma. Con un Mutex, B espera a que A termine, lee 6 y escribe 7.' });
  svg.style.cssText = 'width:100%;height:auto;max-height:calc(var(--u) * 66);display:block;font-family:var(--f-texto)';
  fig.prepend(svg);

  const estilo = {
    titulo: 'fill:var(--tinta);font-size:24px;font-weight:800',
    cab: 'fill:var(--texto-caja-diagrama);font-size:20px;font-weight:800',
    cabCaja: 'fill:var(--caja-diagrama)',
    t: 'fill:var(--tinta-suave);font-family:var(--f-codigo);font-size:18px',
    accion: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:20px;font-weight:600',
    espera: 'fill:var(--tinta-suave);font-family:var(--f-codigo);font-size:20px;font-style:italic',
    mem: 'fill:var(--fondo);stroke:var(--regla);stroke-width:2',
    memCambio: 'fill:var(--fondo);stroke:var(--acento);stroke-width:4',
    valor: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:24px;font-weight:700',
    flecha: 'stroke:var(--acento);stroke-width:3;fill:none',
    malo: 'fill:var(--acento);font-size:22px;font-weight:800',
    bueno: 'fill:var(--tinta);font-size:22px;font-weight:800',
    resalte: 'fill:var(--dorado);opacity:.28',
  };

  const defs = nodo('defs', {}, svg);
  const marca = nodo('marker', { id: 'punta-carrera', viewBox: '0 0 10 10', refX: 8, refY: 5, markerWidth: 6, markerHeight: 6, orient: 'auto-start-reverse' }, defs);
  nodo('path', { d: 'M0,0 L10,5 L0,10 z', style: 'fill:var(--acento)' }, marca);

  const X = { t: 30, a: 270, mem: 500, b: 730 };
  const titulo = nodo('text', { x: 20, y: 30, style: estilo.titulo }, svg, '');
  [['goroutine A', X.a], ['visitas (memoria)', X.mem], ['goroutine B', X.b]].forEach(([texto, x]) => {
    nodo('rect', { x: x - 115, y: 48, width: 230, height: 40, rx: 6, style: estilo.cabCaja }, svg);
    nodo('text', { x, y: 75, 'text-anchor': 'middle', style: estilo.cab }, svg, texto);
  });

  // Eventos de cada fase. quien: A | B · tipo: lee | suma | escribe | lock | espera | unlock
  const FASES = [
    {
      titulo: 'Sin protección: las dos goroutines ejecutan visitas++',
      eventos: [
        { quien: 'A', tipo: 'lee', texto: 'lee visitas → 5', mem: 5 },
        { quien: 'B', tipo: 'lee', texto: 'lee visitas → 5', mem: 5 },
        { quien: 'A', tipo: 'suma', texto: 'suma 1 → 6', mem: 5 },
        { quien: 'B', tipo: 'suma', texto: 'suma 1 → 6', mem: 5 },
        { quien: 'A', tipo: 'escribe', texto: 'escribe 6', mem: 6 },
        { quien: 'B', tipo: 'escribe', texto: 'escribe 6', mem: 6 },
      ],
      final: ['Dos sumas, pero visitas quedó en 6: debía quedar en 7.', 'B leyó antes de que A escribiera. Eso es una condición de carrera.'],
      malo: true,
    },
    {
      titulo: 'Con sync.Mutex: mu.Lock() · visitas++ · mu.Unlock()',
      eventos: [
        { quien: 'A', tipo: 'lock', texto: 'mu.Lock() ✓', mem: 5 },
        { quien: 'B', tipo: 'espera', texto: 'mu.Lock() … espera', mem: 5 },
        { quien: 'A', tipo: 'lee', texto: 'lee visitas → 5', mem: 5 },
        { quien: 'A', tipo: 'escribe', texto: 'suma y escribe 6', mem: 6 },
        { quien: 'A', tipo: 'unlock', texto: 'mu.Unlock()', otro: 'obtiene el candado ✓', mem: 6 },
        { quien: 'B', tipo: 'lee', texto: 'lee visitas → 6', mem: 6 },
        { quien: 'B', tipo: 'escribe', texto: 'suma y escribe 7', mem: 7 },
      ],
      final: ['visitas = 7: correcto.', 'Entre Lock y Unlock solo entra una goroutine; la otra se pausa hasta que el candado se libera.'],
      malo: false,
    },
  ];

  const filas = nodo('g', {}, svg);
  const Y0 = 112, DY = 46;

  function flecha(desdeX, hastaX, y, padre) {
    const x1 = desdeX < hastaX ? desdeX + 10 : desdeX - 10;
    const x2 = desdeX < hastaX ? hastaX - 12 : hastaX + 12;
    nodo('line', { x1, y1: y, x2, y2: y, style: estilo.flecha, 'marker-end': 'url(#punta-carrera)' }, padre);
  }

  function dibujarFase(f, cuantos, conFinal) {
    const fase = FASES[f];
    titulo.textContent = fase.titulo;
    filas.replaceChildren();
    let anterior = 5;
    fase.eventos.slice(0, cuantos).forEach((ev, i) => {
      const y = Y0 + i * DY;
      const g = nodo('g', {}, filas);
      if (i === cuantos - 1) nodo('rect', { x: 10, y: y - 30, width: 980, height: DY - 4, rx: 6, style: estilo.resalte }, g);
      nodo('text', { x: X.t, y, style: estilo.t }, g, `t${i + 1}`);
      const xq = ev.quien === 'A' ? X.a : X.b;
      const xo = ev.quien === 'A' ? X.b : X.a;
      nodo('text', { x: xq, y, 'text-anchor': 'middle', style: ev.tipo === 'espera' ? estilo.espera : estilo.accion }, g, ev.texto);
      if (ev.otro) nodo('text', { x: xo, y, 'text-anchor': 'middle', style: estilo.accion }, g, ev.otro);
      const cambio = ev.mem !== anterior;
      nodo('rect', { x: X.mem - 40, y: y - 26, width: 80, height: 36, rx: 6, style: cambio ? estilo.memCambio : estilo.mem }, g);
      nodo('text', { x: X.mem, y: y + 1, 'text-anchor': 'middle', style: estilo.valor }, g, String(ev.mem));
      if (ev.tipo === 'lee') flecha(X.mem + (xq > X.mem ? 40 : -40), xq + (xq > X.mem ? -95 : 95), y - 8, g);
      if (ev.tipo === 'escribe') flecha(xq + (xq > X.mem ? -95 : 95), X.mem + (xq > X.mem ? 40 : -40), y - 8, g);
      anterior = ev.mem;
    });
    if (conFinal) {
      const y = Y0 + fase.eventos.length * DY + 14;
      fase.final.forEach((l, k) => nodo('text', { x: 20, y: y + k * 30, style: k === 0 ? (fase.malo ? estilo.malo : estilo.bueno) : 'fill:var(--tinta-suave);font-size:19px' }, filas, l));
    }
  }

  // Pasos: 0 cabecera · 1–6 fase 1 · 7 conclusión 1 · 8–14 fase 2 · 15 conclusión 2
  function dibujar(paso) {
    if (paso <= 0) { titulo.textContent = 'visitas empieza en 5. Avanza para ver las dos goroutines.'; filas.replaceChildren(); return; }
    if (paso <= 6) return dibujarFase(0, paso, false);
    if (paso === 7) return dibujarFase(0, 6, true);
    if (paso <= 14) return dibujarFase(1, paso - 7, false);
    dibujarFase(1, 7, true);
  }

  diapositiva.addEventListener('paso', (e) => dibujar(e.detail.paso));
  dibujar(0);
})();
