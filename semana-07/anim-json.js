/* Animación · De struct a JSON y de JSON a struct (encoding/json)
   Salidas verificadas con Go 1.25 (programa de verificación con este mismo struct):
     json.Marshal(Personaje{Nombre: "Aldric", VidaMax: 120, Clase: "Guerrero"})
       → {"nombre":"Aldric","vidaMax":120,"Clase":"Guerrero"}
       (Hechizos vacío con omitempty no aparece; mp, en minúscula, no viaja)
     con Lumen: ... ,"hechizos":["Cura","Destello"]
     json.Unmarshal({"nombre":"Morgana","nivel":3,"clase":"Mago negro"}) → sin error; "nivel" se ignora;
       "clase" llena Clase (al leer no importan las mayúsculas)
     json.Unmarshal({"vidaMax":"setenta"}) → error: json: cannot unmarshal string into Go struct field
       Personaje.vidaMax of type int
   Pasos 1–5: Marshal. Pasos 6–7: Unmarshal. En modo lectura se dibuja el último paso. */
(function () {
  'use strict';
  const NS = 'http://www.w3.org/2000/svg';
  const fig = document.getElementById('anim-json');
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
    'aria-label': 'Un struct Personaje a la izquierda y su JSON a la derecha. Las etiquetas eligen el nombre de cada clave; sin etiqueta se usa el nombre del campo; omitempty quita un campo vacío; un campo en minúscula no viaja. Al leer JSON, una clave desconocida se ignora y un tipo equivocado produce un error.' });
  svg.style.cssText = 'width:100%;height:auto;max-height:calc(var(--u) * 62);display:block;font-family:var(--f-texto);font-variant-ligatures:none';
  fig.prepend(svg);

  const estilo = {
    caja: 'fill:var(--codigo-fondo)',
    codigo: 'fill:var(--codigo-texto);font-family:var(--f-codigo);font-size:17px;white-space:pre',
    codigoActivo: 'fill:var(--codigo-texto);font-family:var(--f-codigo);font-size:17px;font-weight:700;white-space:pre',
    resalte: 'fill:var(--guinda);opacity:0.55',
    resalteMalo: 'fill:none;stroke:var(--acento);stroke-width:3;stroke-dasharray:8 6',
    json: 'fill:var(--tinta);font-family:var(--f-codigo);font-size:19px;font-weight:600;white-space:pre',
    jsonFalta: 'fill:var(--tinta-suave);font-size:17px;font-style:italic;white-space:pre',
    jsonMalo: 'fill:var(--acento);font-family:var(--f-codigo);font-size:19px;font-weight:700;white-space:pre',
    marcoJson: 'fill:var(--superficie);stroke:var(--regla);stroke-width:2.5',
    titulo: 'fill:var(--tinta-suave);font-size:17px;font-weight:700',
    nota: 'fill:var(--tinta);font-size:20px;font-weight:700',
    nota2: 'fill:var(--tinta-suave);font-size:18px',
  };

  // Struct a la izquierda
  const STRUCT = [
    'type Personaje struct {',
    '  Nombre   string   `json:"nombre"`',
    '  VidaMax  int      `json:"vidaMax"`',
    '  Clase    string',
    '  Hechizos []string `json:"hechizos,omitempty"`',
    '  mp       int',
    '}',
  ];
  const yLinea = (i) => 112 + i * 46;
  nodo('rect', { x: 10, y: 74, width: 500, height: 330, rx: 10, style: estilo.caja }, svg);
  const tituloIzq = nodo('text', { x: 20, y: 62, style: estilo.titulo }, svg, 'struct de Go');
  const resaltesIzq = nodo('g', {}, svg);
  const lineasStruct = STRUCT.map((t, i) => nodo('text', { x: 24, y: yLinea(i) + 6, 'xml:space': 'preserve', style: estilo.codigo }, svg, t));

  // JSON a la derecha
  nodo('rect', { x: 600, y: 74, width: 390, height: 330, rx: 10, style: estilo.marcoJson }, svg);
  const tituloDer = nodo('text', { x: 610, y: 62, style: estilo.titulo }, svg, '');
  const capaJson = nodo('g', {}, svg);
  const flechas = nodo('g', {}, svg);
  nodo('defs', {}, svg).innerHTML =
    '<marker id="punta-json" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" fill="var(--tinta)"/></marker>' +
    '<marker id="punta-json-mala" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" fill="var(--acento)"/></marker>';

  const nota = nodo('text', { x: 500, y: 440, 'text-anchor': 'middle', style: estilo.nota }, svg, '');
  const nota2 = nodo('text', { x: 500, y: 470, 'text-anchor': 'middle', style: estilo.nota2 }, svg, '');

  // Cada línea de JSON: [fila, texto, tipo] con tipo 'ok', 'falta' (gris) o 'malo'
  const MARSHAL = [
    [1, '"nombre": "Aldric",', 'ok'],
    [2, '"vidaMax": 120,', 'ok'],
    [3, '"Clase": "Guerrero"', 'ok'],
    [4, '(no aparece: vacío + omitempty)', 'falta'],
    [5, '(no aparece: está en minúscula)', 'falta'],
  ];

  const ESTADOS = [
    { modo: 'marshal', hasta: 0, n: ['Avanza: primero json.Marshal (struct → JSON)', 'y después json.Unmarshal (JSON → struct).'] },
    { modo: 'marshal', hasta: 1, act: 1, n: ['La etiqueta elige el nombre de la clave: Nombre → "nombre".', ''] },
    { modo: 'marshal', hasta: 2, act: 2, n: ['VidaMax → "vidaMax". El número viaja como número, sin comillas.', ''] },
    { modo: 'marshal', hasta: 3, act: 3, n: ['Sin etiqueta, la clave es el nombre del campo: "Clase".', 'Las etiquetas son opcionales: solo cambian el nombre o agregan opciones.'] },
    { modo: 'marshal', hasta: 4, act: 4, n: ['omitempty: si está vacío (el guerrero no sabe magia), no aparece.', 'Con Lumen sí: "hechizos": ["Cura", "Destello"].'] },
    { modo: 'marshal', hasta: 5, act: 5, malo: true, n: ['mp está en minúscula: no se exporta y json no lo ve.', 'Por eso el RPG arma structs aparte para el JSON (PersonajeJSON).'] },
    { modo: 'unmarshal1', act: [1, 3], n: ['Unmarshal: "nivel" no existe en el struct y se ignora, sin error.', '"clase" llena Clase: al leer, las mayúsculas no importan.'] },
    { modo: 'unmarshal2', act: [2], malo: true, n: ['Texto donde va un int: Unmarshal devuelve un error.', 'El servicio responde 400 Bad Request.'] },
  ];

  function flecha(fila, haciaDerecha, mala) {
    const y = yLinea(fila);
    const [x1, x2] = haciaDerecha ? [512, 598] : [598, 512];
    nodo('line', { x1, y1: y, x2, y2: y, style: `stroke:var(${mala ? '--acento' : '--tinta'});stroke-width:3`,
      'marker-end': `url(#${mala ? 'punta-json-mala' : 'punta-json'})` }, flechas);
  }
  function lineaJson(fila, texto, tipo) {
    const st = tipo === 'falta' ? estilo.jsonFalta : tipo === 'malo' ? estilo.jsonMalo : estilo.json;
    nodo('text', { x: tipo === 'falta' ? 640 : 630, y: yLinea(fila) + 6, 'xml:space': 'preserve', style: st }, capaJson, texto);
  }
  function resaltar(fila, malo) {
    nodo('rect', { x: 16, y: yLinea(fila) - 18, width: 488, height: 34, rx: 6, style: malo ? estilo.resalteMalo : estilo.resalte }, resaltesIzq);
  }

  function dibujar(paso) {
    const e = ESTADOS[Math.max(0, Math.min(ESTADOS.length - 1, paso))];
    capaJson.replaceChildren();
    flechas.replaceChildren();
    resaltesIzq.replaceChildren();
    lineasStruct.forEach((l) => l.setAttribute('style', estilo.codigo));

    if (e.modo === 'marshal') {
      tituloIzq.textContent = 'struct de Go: Aldric';
      tituloDer.textContent = e.hasta ? 'json.Marshal(aldric) →' : 'JSON';
      if (e.hasta) {
        lineaJson(0, '{', 'ok');
        MARSHAL.slice(0, e.hasta).forEach(([f, t, tipo]) => lineaJson(f, t, tipo));
        lineaJson(6, '}', 'ok');
      }
      if (e.act) {
        resaltar(e.act, e.malo);
        lineasStruct[e.act].setAttribute('style', estilo.codigoActivo);
        if (e.act <= 3) flecha(e.act, true, false);
      }
    } else if (e.modo === 'unmarshal1') {
      tituloIzq.textContent = 'struct de Go: lo que se llena';
      tituloDer.textContent = '← json.Unmarshal(datos, &p)';
      lineaJson(0, '{', 'ok');
      lineaJson(1, '"nombre": "Morgana",', 'ok');
      lineaJson(2, '"nivel": 3,          ✕ se ignora', 'falta');
      lineaJson(3, '"clase": "Mago negro"', 'ok');
      lineaJson(4, '}', 'ok');
      e.act.forEach((f) => { resaltar(f, false); lineasStruct[f].setAttribute('style', estilo.codigoActivo); flecha(f, false, false); });
    } else {
      tituloIzq.textContent = 'struct de Go';
      tituloDer.textContent = '← json.Unmarshal(datos, &p)';
      lineaJson(0, '{', 'ok');
      lineaJson(1, '"nombre": "Morgana",', 'ok');
      lineaJson(2, '"vidaMax": "setenta"', 'malo');
      lineaJson(3, '}', 'ok');
      lineaJson(5, 'error: cannot unmarshal', 'malo');
      lineaJson(6, 'string into ... of type int', 'malo');
      resaltar(2, true);
      lineasStruct[2].setAttribute('style', estilo.codigoActivo);
      flecha(2, false, true);
    }
    nota.textContent = e.n[0];
    nota2.textContent = e.n[1];
  }

  diapositiva.addEventListener('paso', (ev) => dibujar(ev.detail.paso));
  dibujar(0);
})();
