/* Animación · Qué guarda una variable de interfaz y cómo elige el método
   Un valor de interfaz es un par (tipo dinámico, valor). Al llamar un método, Go busca ese método
   en el conjunto de métodos del tipo dinámico.
   Código representado (verificado con go run; ver ejemplos/notificadores y ejemplos/interfaces):
     var n Notificador                 // (nil, nil)
     n = Correo{direccion: "ana@…"}    // (Correo, copia del struct)
     n.Enviar("hola")                  // llama a Correo.Enviar
     n = Push{dispositivo: "cel-07"}   // (Push, copia del struct)
     n.Enviar("hola")                  // llama a Push.Enviar
     n = SMS{}                         // no compila: Enviar tiene receptor *SMS
     n = &SMS{numero: "099…"}          // (*SMS, dirección)
   En modo lectura se dibuja el estado final (paso 7). */
(function () {
  'use strict';
  const NS = 'http://www.w3.org/2000/svg';
  const fig = document.getElementById('anim-interfaz');
  if (!fig) return;
  const diapositiva = fig.closest('.diapositiva');

  function nodo(etiqueta, atributos, padre, texto) {
    const e = document.createElementNS(NS, etiqueta);
    for (const k in atributos) e.setAttribute(k, atributos[k]);
    if (texto !== undefined) e.textContent = texto;
    if (padre) padre.appendChild(e);
    return e;
  }

  const svg = nodo('svg', { viewBox: '0 0 1000 500', role: 'img',
    'aria-label': 'La variable n de tipo Notificador guarda un tipo dinámico y un valor. Con Correo llama a Correo.Enviar; con Push, a Push.Enviar. SMS no se puede asignar porque su método tiene receptor puntero; un puntero a SMS sí.' });
  svg.style.cssText = 'width:100%;height:auto;max-height:calc(var(--u) * 64);display:block;font-family:var(--f-texto)';
  fig.prepend(svg);

  const estilo = {
    marco: 'fill:var(--superficie);stroke:var(--regla);stroke-width:2.5',
    cabecera: 'fill:var(--caja-diagrama)',
    titulo: 'fill:var(--texto-caja-diagrama);font-weight:800;font-size:21px;font-family:var(--f-codigo)',
    nombre: 'fill:var(--tinta-suave);font-size:18px',
    celda: 'fill:var(--fondo);stroke:var(--regla);stroke-width:2',
    celdaCambio: 'fill:var(--fondo);stroke:var(--dorado);stroke-width:5',
    mono: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:21px;font-weight:600',
    monoSuave: 'fill:var(--tinta-suave);font-family:var(--f-codigo);font-size:19px',
    acento: 'fill:var(--acento);font-size:21px;font-weight:800',
    flecha: 'stroke:var(--acento);stroke-width:3.5;fill:none',
    fila: 'fill:var(--fondo);stroke:var(--regla);stroke-width:1.5',
    filaActiva: 'fill:var(--fondo);stroke:var(--acento);stroke-width:4',
  };

  const defs = nodo('defs', {}, svg);
  const marca = nodo('marker', { id: 'punta-interfaz', viewBox: '0 0 10 10', refX: 8, refY: 5, markerWidth: 6, markerHeight: 6, orient: 'auto-start-reverse' }, defs);
  nodo('path', { d: 'M0,0 L10,5 L0,10 z', style: 'fill:var(--acento)' }, marca);

  nodo('rect', { x: 0, y: 0, width: 1000, height: 50, rx: 8, style: 'fill:var(--codigo-fondo)' }, svg);
  const linea = nodo('text', { x: 20, y: 33, style: 'fill:var(--codigo-texto);font-family:var(--f-codigo);font-size:22px;font-weight:600' }, svg, '');

  // ---- La variable de interfaz ----
  nodo('rect', { x: 20, y: 80, width: 430, height: 270, rx: 8, style: estilo.marco }, svg);
  nodo('rect', { x: 20, y: 80, width: 430, height: 46, rx: 8, style: estilo.cabecera }, svg);
  nodo('text', { x: 38, y: 111, style: estilo.titulo }, svg, 'n · Notificador');
  nodo('text', { x: 45, y: 160, style: estilo.nombre }, svg, 'tipo dinámico');
  const cajaTipo = nodo('rect', { x: 45, y: 170, width: 380, height: 52, rx: 6, style: estilo.celda }, svg);
  const tipo = nodo('text', { x: 62, y: 204, style: estilo.mono }, svg, '');
  nodo('text', { x: 45, y: 256, style: estilo.nombre }, svg, 'valor');
  const cajaValor = nodo('rect', { x: 45, y: 266, width: 380, height: 52, rx: 6, style: estilo.celda }, svg);
  const valor = nodo('text', { x: 62, y: 300, style: estilo.mono }, svg, '');

  // ---- Conjuntos de métodos ----
  nodo('rect', { x: 560, y: 80, width: 420, height: 270, rx: 8, style: estilo.marco }, svg);
  nodo('rect', { x: 560, y: 80, width: 420, height: 46, rx: 8, style: estilo.cabecera }, svg);
  nodo('text', { x: 578, y: 111, style: estilo.titulo }, svg, 'conjuntos de métodos');
  const FILAS = [
    ['Correo', 'Enviar ✓', '(valor)'],
    ['Push', 'Enviar ✓', '(valor)'],
    ['SMS', '—', '(no lo tiene)'],
    ['*SMS', 'Enviar ✓', '(puntero)'],
  ];
  const filas = FILAS.map(([t, m, n], i) => {
    const y = 140 + i * 52;
    const r = nodo('rect', { x: 578, y, width: 384, height: 44, rx: 6, style: estilo.fila }, svg);
    nodo('text', { x: 594, y: y + 29, style: estilo.mono }, svg, t);
    nodo('text', { x: 690, y: y + 29, style: estilo.mono }, svg, m);
    nodo('text', { x: 830, y: y + 29, style: estilo.monoSuave }, svg, n);
    return { r, y };
  });
  const flecha = nodo('path', { style: estilo.flecha, 'marker-end': 'url(#punta-interfaz)' }, svg);
  flecha.style.transition = 'opacity 400ms ease';

  // ---- Salida o error ----
  nodo('rect', { x: 20, y: 380, width: 960, height: 100, rx: 8, style: 'fill:var(--codigo-fondo)' }, svg);
  nodo('text', { x: 40, y: 412, style: 'fill:var(--dorado);font-family:var(--f-codigo);font-size:17px' }, svg, 'salida o mensaje del compilador');
  const salida = nodo('text', { x: 40, y: 452, style: 'fill:var(--codigo-texto);font-family:var(--f-codigo);font-size:21px;font-weight:600' }, svg, '');

  const ESTADOS = [
    { linea: 'Avanza para ejecutar línea por línea', tipo: '', valor: '', fila: -1, salida: '' },
    { linea: 'var n Notificador', tipo: 'nil', valor: 'nil', fila: -1, salida: 'n == nil es true: todavía no guarda nada' },
    { linea: 'n = Correo{direccion: "ana@mail.ec"}', tipo: 'Correo', valor: '{direccion: "ana@mail.ec"}', fila: -1, salida: 'compila: Correo tiene Enviar(string) string', cambio: true },
    { linea: 'n.Enviar("hola")', tipo: 'Correo', valor: '{direccion: "ana@mail.ec"}', fila: 0, salida: 'Correo a ana@mail.ec: hola' },
    { linea: 'n = Push{dispositivo: "celular-07"}', tipo: 'Push', valor: '{dispositivo: "celular-07"}', fila: -1, salida: 'la misma variable ahora guarda otro tipo', cambio: true },
    { linea: 'n.Enviar("hola")', tipo: 'Push', valor: '{dispositivo: "celular-07"}', fila: 1, salida: 'Push a celular-07: hola' },
    { linea: 'n = SMS{}', tipo: 'Push', valor: '{dispositivo: "celular-07"}', fila: 2, salida: 'no compila: SMS does not implement Notificador (method Enviar has pointer receiver)', error: true },
    { linea: 'n = &SMS{numero: "0991234567"}', tipo: '*SMS', valor: 'dirección de un SMS', fila: 3, salida: 'compila: el conjunto de métodos de *SMS sí tiene Enviar', cambio: true },
  ];

  function dibujar(paso) {
    const e = ESTADOS[Math.max(0, Math.min(7, paso))];
    linea.textContent = e.linea;
    tipo.textContent = e.tipo;
    valor.textContent = e.valor;
    cajaTipo.setAttribute('style', e.cambio ? estilo.celdaCambio : estilo.celda);
    cajaValor.setAttribute('style', e.cambio ? estilo.celdaCambio : estilo.celda);
    filas.forEach((f, i) => f.r.setAttribute('style', i === e.fila ? estilo.filaActiva : estilo.fila));
    if (e.fila >= 0 && !e.error) {
      const y = filas[e.fila].y + 22;
      flecha.setAttribute('d', `M430,196 C500,196 510,${y} 572,${y}`);
      flecha.style.opacity = 1;
    } else {
      flecha.style.opacity = 0;
    }
    salida.textContent = e.salida;
    salida.setAttribute('style', 'font-family:var(--f-codigo);font-size:' + (e.error ? '18px' : '21px') + ';font-weight:600;fill:' + (e.error ? '#F28DB8' : 'var(--codigo-texto)'));
  }

  diapositiva.addEventListener('paso', (ev) => dibujar(ev.detail.paso));
  dibujar(0);
})();
