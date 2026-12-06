/* Animación · go y sync.WaitGroup en una línea de tiempo
   main lanza tres goroutines con go. Fase 1 (pasos 1–2): sin WaitGroup, main termina y el programa
   corta las goroutines (verificado: un main que solo lanza goroutines y retorna termina sin esperarlas).
   Fase 2 (pasos 3–7): Add(1) por goroutine, Wait bloquea a main y cada Done baja el contador; cuando
   llega a 0, Wait devuelve. El orden en que terminan es uno de los posibles: cambia en cada ejecución.
   Paso 8: la misma WaitGroup se reutiliza en una segunda ronda (verificado con ejemplos/goroutines:
   dos rondas con la misma WaitGroup). Las duraciones son ilustrativas: el eje es el orden, no milisegundos.
   En modo lectura se dibuja el estado final (paso 8). */
(function () {
  'use strict';
  const NS = 'http://www.w3.org/2000/svg';
  const fig = document.getElementById('anim-waitgroup');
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
    'aria-label': 'Línea de tiempo de main y tres goroutines. Sin WaitGroup, main termina y las goroutines se cortan. Con WaitGroup, main espera en Wait hasta que el contador llega a cero; la misma WaitGroup sirve para una segunda ronda.' });
  svg.style.cssText = 'width:100%;height:auto;max-height:calc(var(--u) * 62);display:block;font-family:var(--f-texto);font-variant-ligatures:none';
  fig.prepend(svg);

  const estilo = {
    carril: 'fill:var(--superficie);stroke:var(--regla);stroke-width:2',
    nombre: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:20px;font-weight:700',
    corre: 'fill:var(--caja-diagrama)',
    espera: 'fill:none;stroke:var(--acento);stroke-width:4;stroke-dasharray:10 7',
    cortada: 'fill:var(--caja-diagrama);opacity:0.35',
    marca: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:16px;font-weight:600',
    marcaMala: 'fill:var(--acento);font-size:26px;font-weight:900',
    contador: 'fill:var(--guinda)',
    textoContador: 'fill:#FFFFFF;font-family:var(--f-codigo);font-size:20px;font-weight:700',
    nota: 'fill:var(--tinta);font-size:21px;font-weight:700',
    nota2: 'fill:var(--tinta-suave);font-size:19px',
    eje: 'fill:var(--tinta-suave);font-size:16px',
  };

  // Línea de código arriba
  nodo('rect', { x: 0, y: 0, width: 1000, height: 50, rx: 8, style: 'fill:var(--codigo-fondo)' }, svg);
  const linea = nodo('text', { x: 20, y: 33, style: 'fill:var(--codigo-texto);font-family:var(--f-codigo);font-size:21px;font-weight:600' }, svg, '');

  // Contador de la WaitGroup
  const grupoContador = nodo('g', {}, svg);
  nodo('rect', { x: 770, y: 62, width: 210, height: 44, rx: 22, style: estilo.contador }, grupoContador);
  const textoContador = nodo('text', { x: 875, y: 91, 'text-anchor': 'middle', style: estilo.textoContador }, grupoContador, '');

  // Carriles: main y tres goroutines. Tiempo t (0 a 10) → x
  const X0 = 170, X1 = 970;
  const x = (t) => X0 + (X1 - X0) * t / 10;
  const CARRILES = ['main', 'g1', 'g2', 'g3'];
  const yCarril = (i) => 125 + i * 62;
  CARRILES.forEach((n, i) => {
    nodo('rect', { x: X0, y: yCarril(i), width: X1 - X0, height: 40, rx: 6, style: estilo.carril }, svg);
    nodo('text', { x: X0 - 14, y: yCarril(i) + 27, 'text-anchor': 'end', style: estilo.nombre }, svg, n === 'main' ? 'main' : 'goroutine ' + n.slice(1));
  });
  nodo('text', { x: X1, y: yCarril(3) + 62, 'text-anchor': 'end', style: estilo.eje }, svg, 'tiempo →');

  const capa = nodo('g', {}, svg);
  const nota = nodo('text', { x: 500, y: 418, 'text-anchor': 'middle', style: estilo.nota }, svg, '');
  const nota2 = nodo('text', { x: 500, y: 452, 'text-anchor': 'middle', style: estilo.nota2 }, svg, '');

  // Segmento: [carril, t0, t1, tipo, rótulo opcional al final]
  function segmento(c, t0, t1, tipo, rotulo) {
    const y = yCarril(c);
    if (tipo === 'espera') {
      nodo('rect', { x: x(t0), y: y + 4, width: x(t1) - x(t0), height: 32, rx: 4, style: estilo.espera }, capa);
    } else {
      nodo('rect', { x: x(t0), y: y + 4, width: x(t1) - x(t0), height: 32, rx: 4, style: tipo === 'cortada' ? estilo.cortada : estilo.corre }, capa);
    }
    if (tipo === 'cortada') {
      nodo('text', { x: x(t1) + 4, y: y + 30, style: estilo.marcaMala }, capa, '✕');
    }
    if (rotulo) {
      nodo('text', { x: x(t1) + (tipo === 'cortada' ? 30 : 6), y: y + 27, style: estilo.marca }, capa, rotulo);
    }
  }
  function flecha(t, c) { // de main a la goroutine c: «go»
    nodo('line', { x1: x(t), y1: yCarril(0) + 36, x2: x(t), y2: yCarril(c) + 4, style: 'stroke:var(--tinta);stroke-width:2.5' }, capa);
    nodo('circle', { cx: x(t), cy: yCarril(c) + 6, r: 5, style: 'fill:var(--tinta)' }, capa);
  }

  const LANZAR = [[0.4, 1], [0.7, 2], [1.0, 3]];
  const ESTADOS = [
    { linea: 'Avanza: primero sin WaitGroup, después con ella', seg: [] },
    { linea: 'for i := 1; i <= 3; i++ { go trabajar(i) }', lanzar: true,
      seg: [[0, 0, 1.3, 'corre'], [1, 0.4, 1.3, 'corre'], [2, 0.7, 1.3, 'corre'], [3, 1.0, 1.3, 'corre']],
      n: ['go lanza cada función en una goroutine nueva y main sigue de largo.', 'No espera a que terminen: no hay ninguna relación entre ellas.'] },
    { linea: '}  // fin de main', lanzar: true,
      seg: [[0, 0, 1.5, 'corre', 'fin'], [1, 0.4, 1.5, 'cortada'], [2, 0.7, 1.5, 'cortada'], [3, 1.0, 1.5, 'cortada']],
      n: ['Cuando main termina, el programa termina y corta las goroutines.', 'Lo más probable: no alcanza a imprimirse nada.'] },
    { linea: 'wg.Add(1)  ·  go trabajar(i, &wg)      // tres veces', lanzar: true, cont: 3,
      seg: [[0, 0, 1.3, 'corre'], [1, 0.4, 1.3, 'corre'], [2, 0.7, 1.3, 'corre'], [3, 1.0, 1.3, 'corre']],
      n: ['Add(1) antes de cada go: el contador anota cuántas faltan.', 'Se suma antes de lanzar, no adentro de la goroutine.'] },
    { linea: 'wg.Wait()', lanzar: true, cont: 3,
      seg: [[0, 0, 1.3, 'corre'], [0, 1.3, 2.6, 'espera'], [1, 0.4, 2.6, 'corre'], [2, 0.7, 2.6, 'corre'], [3, 1.0, 2.6, 'corre']],
      n: ['Wait bloquea a main mientras el contador no sea 0.', 'main se pausa; las goroutines siguen trabajando.'] },
    { linea: 'goroutine 2: defer wg.Done()', lanzar: true, cont: 2,
      seg: [[0, 0, 1.3, 'corre'], [0, 1.3, 3.8, 'espera'], [1, 0.4, 3.8, 'corre'], [2, 0.7, 3.4, 'corre', 'Done'], [3, 1.0, 3.8, 'corre']],
      n: ['Cada Done baja el contador en 1. Faltan 2.', 'Terminó primero la goroutine 2: el orden lo decide el planificador.'] },
    { linea: 'goroutine 1: defer wg.Done()', lanzar: true, cont: 1,
      seg: [[0, 0, 1.3, 'corre'], [0, 1.3, 5.2, 'espera'], [1, 0.4, 4.8, 'corre', 'Done'], [2, 0.7, 3.4, 'corre', 'Done'], [3, 1.0, 5.2, 'corre']],
      n: ['Falta 1. main sigue esperando.', ''] },
    { linea: 'goroutine 3: defer wg.Done()  →  Wait devuelve', lanzar: true, cont: 0,
      seg: [[0, 0, 1.3, 'corre'], [0, 1.3, 6.2, 'espera'], [0, 6.2, 7.2, 'corre', 'sigue'], [1, 0.4, 4.8, 'corre', 'Done'], [2, 0.7, 3.4, 'corre', 'Done'], [3, 1.0, 6.2, 'corre', 'Done']],
      n: ['Contador en 0: Wait devuelve y main continúa.', 'Ahora sí terminaron las tres antes que main.'] },
    { linea: 'wg.Add(2)  ·  dos go  ·  wg.Wait()      // la misma wg', lanzar: true, cont: 0, ronda2: true,
      seg: [[0, 0, 1.3, 'corre'], [0, 1.3, 6.2, 'espera'], [0, 6.2, 7.0, 'corre'], [0, 7.0, 8.9, 'espera'], [0, 8.9, 9.6, 'corre'],
        [1, 0.4, 4.8, 'corre', 'Done'], [2, 0.7, 3.4, 'corre', 'Done'], [3, 1.0, 6.2, 'corre', 'Done'],
        [1, 7.2, 8.9, 'corre'], [2, 7.4, 8.4, 'corre']],
      n: ['Segunda ronda con la misma WaitGroup: se puede reutilizar.', 'Add, Done y Wait son seguros aunque los llamen varias goroutines a la vez.'] },
  ];

  function dibujar(paso) {
    const e = ESTADOS[Math.max(0, Math.min(ESTADOS.length - 1, paso))];
    capa.replaceChildren();
    linea.textContent = e.linea;
    if (e.lanzar) LANZAR.forEach(([t, c]) => flecha(t, c));
    if (e.ronda2) { flecha(7.2, 1); flecha(7.4, 2); }
    e.seg.forEach((s) => segmento(...s));
    grupoContador.style.opacity = e.cont === undefined ? 0 : 1;
    textoContador.textContent = 'contador: ' + (e.cont === undefined ? '' : e.cont);
    nota.textContent = e.n ? e.n[0] : '';
    nota2.textContent = e.n ? e.n[1] : '';
  }

  diapositiva.addEventListener('paso', (ev) => dibujar(ev.detail.paso));
  dibujar(0);
})();
