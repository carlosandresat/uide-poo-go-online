/* Animación · Canales sin búfer y con búfer
   Una goroutine emisora envía y main recibe. Estados verificados con ejemplos/goroutines y con el reto 2
   (un envío sin receptor en un canal sin búfer bloquea; si nadie más puede avanzar, deadlock).
   Fase 1, make(chan int): el envío espera a que alguien reciba (pasos 1–2).
   Fase 2, make(chan int, 2): el envío solo espera si el búfer está lleno; los valores salen en orden;
   después de close se reciben los que quedaban y luego el valor cero con ok == false (pasos 3–8).
   En modo lectura se dibuja el estado final (paso 8). */
(function () {
  'use strict';
  const NS = 'http://www.w3.org/2000/svg';
  const fig = document.getElementById('anim-canales');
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
    'aria-label': 'En un canal sin búfer, el emisor espera hasta que main recibe. En un canal con búfer de 2, el emisor envía dos valores sin esperar, se bloquea en el tercero hasta que main recibe el primero; al cerrar, main recibe lo que quedaba y luego el valor cero con ok falso.' });
  svg.style.cssText = 'width:100%;height:auto;max-height:calc(var(--u) * 62);display:block;font-family:var(--f-texto);font-variant-ligatures:none';
  fig.prepend(svg);

  const estilo = {
    marco: 'fill:var(--superficie);stroke:var(--regla);stroke-width:2.5',
    bloqueado: 'fill:var(--superficie);stroke:var(--acento);stroke-width:4;stroke-dasharray:10 7',
    cabecera: 'fill:var(--caja-diagrama)',
    titulo: 'fill:var(--texto-caja-diagrama);font-weight:800;font-size:20px',
    accion: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:20px;font-weight:600',
    estado: 'fill:var(--tinta-suave);font-size:18px',
    estadoMalo: 'fill:var(--acento);font-size:18px;font-weight:800',
    tubo: 'fill:var(--fondo);stroke:var(--caja-diagrama);stroke-width:4',
    ranura: 'fill:var(--superficie);stroke:var(--regla);stroke-width:2',
    ficha: 'fill:var(--guinda)',
    textoFicha: 'fill:#FFFFFF;font-family:var(--f-codigo);font-size:26px;font-weight:700',
    rotulo: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:19px;font-weight:700',
    nota: 'fill:var(--tinta);font-size:21px;font-weight:700',
  };

  nodo('rect', { x: 0, y: 0, width: 1000, height: 50, rx: 8, style: 'fill:var(--codigo-fondo)' }, svg);
  const linea = nodo('text', { x: 20, y: 33, style: 'fill:var(--codigo-texto);font-family:var(--f-codigo);font-size:22px;font-weight:600' }, svg, '');

  function carril(x, nombre) {
    const caja = nodo('rect', { x, y: 80, width: 260, height: 230, rx: 8, style: estilo.marco }, svg);
    nodo('rect', { x, y: 80, width: 260, height: 44, rx: 8, style: estilo.cabecera }, svg);
    nodo('text', { x: x + 130, y: 109, 'text-anchor': 'middle', style: estilo.titulo }, svg, nombre);
    const accion = nodo('text', { x: x + 130, y: 190, 'text-anchor': 'middle', style: estilo.accion }, svg, '');
    const estado = nodo('text', { x: x + 130, y: 240, 'text-anchor': 'middle', style: estilo.estado }, svg, '');
    return { caja, accion, estado };
  }
  const emisor = carril(20, 'goroutine emisora');
  const receptor = carril(720, 'main (receptor)');

  // El canal: un tubo con 0 o 2 ranuras
  const canal = nodo('g', {}, svg);
  const rotuloCanal = nodo('text', { x: 500, y: 110, 'text-anchor': 'middle', style: estilo.rotulo }, svg, '');
  const nota = nodo('text', { x: 500, y: 380, 'text-anchor': 'middle', style: estilo.nota }, svg, '');
  const nota2 = nodo('text', { x: 500, y: 418, 'text-anchor': 'middle', style: 'fill:var(--tinta-suave);font-size:19px' }, svg, '');

  function dibujarCanal(cap, valores, cerrado) {
    canal.replaceChildren();
    if (cap === 0) {
      nodo('rect', { x: 300, y: 180, width: 400, height: 28, rx: 14, style: estilo.tubo }, canal);
      nodo('text', { x: 500, y: 250, 'text-anchor': 'middle', style: estilo.estado }, canal, 'sin búfer: la entrega es de mano en mano');
    } else {
      nodo('rect', { x: 330, y: 150, width: 340, height: 90, rx: 14, style: estilo.tubo }, canal);
      for (let i = 0; i < cap; i++) {
        const x = 360 + i * 150;
        nodo('rect', { x, y: 165, width: 130, height: 60, rx: 8, style: estilo.ranura }, canal);
        const v = valores[cap - 1 - i]; // el más antiguo queda a la derecha, junto al receptor
        if (v !== undefined) {
          nodo('rect', { x: x + 6, y: 171, width: 118, height: 48, rx: 8, style: estilo.ficha }, canal);
          nodo('text', { x: x + 65, y: 205, 'text-anchor': 'middle', style: estilo.textoFicha }, canal, String(v));
        }
      }
      nodo('text', { x: 500, y: 270, 'text-anchor': 'middle', style: estilo.estado }, canal, `len ${valores.length} · cap ${cap}${cerrado ? ' · cerrado' : ''}`);
      nodo('text', { x: 345, y: 140, style: estilo.estado }, canal, 'sale primero →');
    }
    if (cerrado) {
      nodo('line', { x1: 690, y1: 140, x2: 690, y2: 250, style: 'stroke:var(--acento);stroke-width:6' }, canal);
    }
  }

  const ESTADOS = [
    { linea: 'Avanza para ver los dos casos', cap: 0, v: [], e: ['', ''], r: ['', ''] },
    { linea: 'ch := make(chan int)  ·  emisora: ch <- 1', cap: 0, v: [], e: ['ch <- 1', 'bloqueada: espera a un receptor'], eb: true, r: ['(haciendo otra cosa)', ''], rot: 'make(chan int)', n: ['El envío no termina hasta que alguien recibe.', ''] },
    { linea: 'main: v := <-ch', cap: 0, v: [], e: ['ch <- 1 ✓', 'continúa'], r: ['v := <-ch', 'recibe 1'], rot: 'make(chan int)', n: ['Envío y recepción ocurren juntos: se sincronizan.', 'Si nadie recibiera nunca, Go detiene el programa con «deadlock».'] },
    { linea: 'ch := make(chan int, 2)  ·  emisora: ch <- 1', cap: 2, v: [1], e: ['ch <- 1 ✓', 'hay espacio: continúa'], r: ['(haciendo otra cosa)', ''], rot: 'make(chan int, 2)', n: ['Con búfer, el envío no espera mientras haya espacio.', ''] },
    { linea: 'emisora: ch <- 2', cap: 2, v: [1, 2], e: ['ch <- 2 ✓', 'hay espacio: continúa'], r: ['(haciendo otra cosa)', ''], rot: 'make(chan int, 2)', n: ['El búfer se llenó.', ''] },
    { linea: 'emisora: ch <- 3', cap: 2, v: [1, 2], e: ['ch <- 3', 'bloqueada: el búfer está lleno'], eb: true, r: ['(haciendo otra cosa)', ''], rot: 'make(chan int, 2)', n: ['Búfer lleno: ahora sí espera.', ''] },
    { linea: 'main: v := <-ch', cap: 2, v: [2, 3], e: ['ch <- 3 ✓', 'se libera un espacio: continúa'], r: ['v := <-ch', 'recibe 1 (el primero que entró)'], rot: 'make(chan int, 2)', n: ['Los valores salen en el orden en que entraron.', ''] },
    { linea: 'emisora: close(ch)  ·  main: for v := range ch', cap: 2, v: [], cerrado: true, e: ['close(ch)', 'ya no puede enviar'], r: ['for v := range ch', 'recibe 2 y 3; luego termina'], rot: 'make(chan int, 2)', n: ['Cerrar no borra lo que quedaba: range lo recibe todo.', 'Enviar a un canal cerrado o cerrarlo dos veces produce panic.'] },
    { linea: 'main: v, ok := <-ch', cap: 2, v: [], cerrado: true, e: ['(terminó)', ''], r: ['v, ok := <-ch', 'v = 0 · ok = false'], rot: 'make(chan int, 2)', n: ['Cerrado y vacío: valor cero y ok == false, sin bloquear.', ''] },
  ];

  function dibujar(paso) {
    const e = ESTADOS[Math.max(0, Math.min(8, paso))];
    linea.textContent = e.linea;
    emisor.accion.textContent = e.e[0];
    emisor.estado.textContent = e.e[1];
    emisor.estado.setAttribute('style', e.eb ? estilo.estadoMalo : estilo.estado);
    emisor.caja.setAttribute('style', e.eb ? estilo.bloqueado : estilo.marco);
    receptor.accion.textContent = e.r[0];
    receptor.estado.textContent = e.r[1];
    rotuloCanal.textContent = paso === 0 ? '' : e.rot;
    dibujarCanal(e.cap, e.v, e.cerrado);
    canal.style.opacity = paso === 0 ? 0 : 1;
    nota.textContent = e.n ? e.n[0] : '';
    nota2.textContent = e.n ? e.n[1] : '';
  }

  diapositiva.addEventListener('paso', (ev) => dibujar(ev.detail.paso));
  dibujar(0);
})();
