/* Animación · Cómo el enrutador (http.ServeMux) elige el handler
   Las rutas son las del proyecto RPG de la semana 7 (proyecto-rpg/servidor/servidor.go).
   Cada paso es una solicitud. Resultados verificados con httptest y Go 1.25 (Go 1.22+ admite el
   método y los comodines en el patrón):
     GET /grupo/2              → GET /grupo/{n}, PathValue("n") = "2", 200
     GET /grupo/7              → el mismo patrón; el handler no encuentra el personaje y responde 404
     POST /tienda/compras      → comprar, 201
     DELETE /tienda            → la ruta existe solo con GET: el enrutador responde 405 (Allow: GET, HEAD)
     GET /posada               → ningún patrón coincide: el enrutador responde 404 page not found
     POST /combate?enemigo=... → la consulta no es parte del patrón; Query().Get("enemigo") = "golem", 201
     HandleFunc("/estado", h)  → sin método en el patrón: atiende GET, POST y cualquier otro
   En modo lectura se dibuja el último paso. */
(function () {
  'use strict';
  const NS = 'http://www.w3.org/2000/svg';
  const fig = document.getElementById('anim-enrutador');
  if (!fig) return;
  const diapositiva = fig.closest('.diapositiva');

  function nodo(etiqueta, atributos, padre, texto) {
    const e = document.createElementNS(NS, etiqueta);
    for (const k in atributos) e.setAttribute(k, atributos[k]);
    if (texto !== undefined) e.textContent = texto;
    if (padre) padre.appendChild(e);
    return e;
  }

  const svg = nodo('svg', { viewBox: '0 0 1000 480', role: 'img',
    'aria-label': 'Una solicitud llega al enrutador, que la compara con los patrones registrados (método y ruta). Si coincide, llama al handler; si la ruta existe con otro método, responde 405; si no existe, 404. El comodín {n} se lee con PathValue y los parámetros de la URL con Query().Get.' });
  svg.style.cssText = 'width:100%;height:auto;max-height:calc(var(--u) * 62);display:block;font-family:var(--f-texto);font-variant-ligatures:none';
  fig.prepend(svg);

  const estilo = {
    marco: 'fill:var(--superficie);stroke:var(--regla);stroke-width:2.5',
    cabecera: 'fill:var(--caja-diagrama)',
    titulo: 'fill:var(--texto-caja-diagrama);font-weight:800;font-size:19px',
    fila: 'fill:none',
    filaActiva: 'fill:var(--guinda);opacity:0.16;stroke:var(--guinda);stroke-width:2.5',
    filaCasi: 'fill:none;stroke:var(--acento);stroke-width:2.5;stroke-dasharray:8 6',
    patron: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:18px',
    patronActivo: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:18px;font-weight:700',
    metodo: 'fill:var(--tinta-suave);font-family:var(--f-codigo);font-size:18px;font-weight:700',
    handler: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:20px;font-weight:700',
    detalle: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:17px',
    detalle2: 'fill:var(--tinta-suave);font-size:17px',
    codigoBien: 'fill:var(--caja-diagrama)',
    codigoMal: 'fill:var(--acento)',
    textoCodigo: 'fill:#FFFFFF;font-family:var(--f-codigo);font-size:24px;font-weight:700',
    nota: 'fill:var(--tinta);font-size:20px;font-weight:700',
  };

  // La solicitud, arriba
  nodo('rect', { x: 0, y: 0, width: 1000, height: 50, rx: 8, style: 'fill:var(--codigo-fondo)' }, svg);
  const solicitud = nodo('text', { x: 20, y: 34, style: 'fill:var(--codigo-texto);font-family:var(--f-codigo);font-size:23px;font-weight:700' }, svg, '');

  // Tabla de patrones (izquierda)
  const PATRONES = [
    ['GET', '/grupo'], ['GET', '/grupo/{n}'], ['PUT', '/grupo/{n}/arma'], ['GET', '/tienda'],
    ['POST', '/tienda/compras'], ['POST', '/combate'], ['GET', '/combate'], ['DELETE', '/combate'],
  ];
  nodo('rect', { x: 20, y: 66, width: 440, height: 368, rx: 8, style: estilo.marco }, svg);
  nodo('rect', { x: 20, y: 66, width: 440, height: 40, rx: 8, style: estilo.cabecera }, svg);
  nodo('text', { x: 240, y: 93, 'text-anchor': 'middle', style: estilo.titulo }, svg, 'mux.HandleFunc(patrón, handler)');
  const yFila = (i) => 114 + i * 39;
  const resaltes = nodo('g', {}, svg);
  const filas = PATRONES.map(([m, r], i) => {
    nodo('text', { x: 40, y: yFila(i) + 26, style: estilo.metodo }, svg, m);
    return nodo('text', { x: 130, y: yFila(i) + 26, style: estilo.patron }, svg, r);
  });

  // Resultado (derecha)
  nodo('rect', { x: 500, y: 66, width: 480, height: 368, rx: 8, style: estilo.marco }, svg);
  nodo('rect', { x: 500, y: 66, width: 480, height: 40, rx: 8, style: estilo.cabecera }, svg);
  nodo('text', { x: 740, y: 93, 'text-anchor': 'middle', style: estilo.titulo }, svg, 'Qué pasa');
  const quien = nodo('text', { x: 520, y: 146, style: estilo.detalle2 }, svg, '');
  const handler = nodo('text', { x: 520, y: 180, style: estilo.handler }, svg, '');
  const det1 = nodo('text', { x: 520, y: 228, style: estilo.detalle }, svg, '');
  const det2 = nodo('text', { x: 520, y: 260, style: estilo.detalle }, svg, '');
  const det3 = nodo('text', { x: 520, y: 292, style: estilo.detalle2 }, svg, '');
  const cajaCodigo = nodo('rect', { x: 520, y: 330, width: 440, height: 80, rx: 10, style: estilo.codigoBien }, svg);
  const textoCodigo = nodo('text', { x: 740, y: 381, 'text-anchor': 'middle', style: estilo.textoCodigo }, svg, '');

  const nota = nodo('text', { x: 500, y: 468, 'text-anchor': 'middle', style: estilo.nota }, svg, '');

  const ESTADOS = [
    { sol: 'Avanza: cada paso es una solicitud distinta', n: 'Go 1.22+: el patrón lleva el método y comodines como {n}.' },
    { sol: 'GET /grupo/2', fila: 1, quien: 'Coincide el patrón GET /grupo/{n}', h: 'verPersonaje(w, r)',
      d: ['r.PathValue("n")  →  "2"', 'personaje 2: Lumen', 'El comodín toma el trozo de la ruta.'], cod: '200 OK · JSON de Lumen', bien: true,
      n: 'El comodín {n} acepta cualquier valor en ese trozo de la ruta.' },
    { sol: 'GET /grupo/7', fila: 1, quien: 'Coincide el mismo patrón', h: 'verPersonaje(w, r)',
      d: ['r.PathValue("n")  →  "7"', 'grupo.Miembro(6) → error', 'Este 404 lo decide el handler.'], cod: '404 Not Found', bien: false,
      n: 'El enrutador solo mira la forma de la ruta; si el 7 existe lo decide el handler.' },
    { sol: 'POST /tienda/compras   {"producto": 8}', fila: 4, quien: 'Coincide POST /tienda/compras', h: 'comprar(w, r)',
      d: ['json.NewDecoder(r.Body).Decode(&pedido)', 'compra la Poción', 'El cuerpo trae los datos en JSON.'], cod: '201 Created', bien: true,
      n: 'POST crea algo nuevo (una compra): responde 201.' },
    { sol: 'DELETE /tienda', casi: 3, quien: 'La ruta existe, pero solo con GET', h: '(no se llama a ningún handler)',
      d: ['Allow: GET, HEAD', '', 'Responde el propio enrutador.'], cod: '405 Method Not Allowed', bien: false,
      n: 'Método equivocado: 405, y el encabezado Allow dice cuáles sirven.' },
    { sol: 'GET /posada', quien: 'Ningún patrón coincide', h: '(no se llama a ningún handler)',
      d: ['404 page not found', '', 'Responde el propio enrutador.'], cod: '404 Not Found', bien: false,
      n: 'Ruta inexistente: 404, sin escribir ni una línea de código.' },
    { sol: 'POST /combate?enemigo=golem', fila: 5, quien: 'Coincide POST /combate', h: 'empezarCombate(w, r)',
      d: ['r.URL.Query().Get("enemigo")  →  "golem"', 'combate contra un gólem', 'Lo que va después de ? no es parte del patrón.'], cod: '201 Created', bien: true,
      n: 'Los parámetros de la URL (?clave=valor) se leen con r.URL.Query().Get.' },
    { sol: 'mux.HandleFunc("/estado", h)   ·   GET o POST /estado', quien: 'Patrón sin método', h: 'h(w, r)',
      d: ['GET /estado   →  h,  r.Method == "GET"', 'POST /estado  →  h,  r.Method == "POST"', 'Sin método en el patrón, atiende todos.'], cod: '200 OK con cualquier método', bien: true,
      n: 'Sin método, el handler mira r.Method. Antes de Go 1.22 se usaba gorilla/mux.' },
  ];

  function dibujar(paso) {
    const e = ESTADOS[Math.max(0, Math.min(ESTADOS.length - 1, paso))];
    solicitud.textContent = e.sol;
    resaltes.replaceChildren();
    filas.forEach((f, i) => f.setAttribute('style', i === e.fila ? estilo.patronActivo : estilo.patron));
    if (e.fila !== undefined) nodo('rect', { x: 28, y: yFila(e.fila) + 2, width: 424, height: 35, rx: 6, style: estilo.filaActiva }, resaltes);
    if (e.casi !== undefined) nodo('rect', { x: 28, y: yFila(e.casi) + 2, width: 424, height: 35, rx: 6, style: estilo.filaCasi }, resaltes);
    quien.textContent = e.quien || '';
    handler.textContent = e.h || '';
    const d = e.d || ['', '', ''];
    det1.textContent = d[0];
    det2.textContent = d[1];
    det3.textContent = d[2];
    const hay = e.cod !== undefined;
    cajaCodigo.style.opacity = hay ? 1 : 0;
    cajaCodigo.setAttribute('style', e.bien ? estilo.codigoBien : estilo.codigoMal);
    cajaCodigo.style.opacity = hay ? 1 : 0;
    textoCodigo.textContent = e.cod || '';
    nota.textContent = e.n || '';
  }

  diapositiva.addEventListener('paso', (ev) => dibujar(ev.detail.paso));
  dibujar(0);
})();
