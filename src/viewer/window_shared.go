// SPDX-License-Identifier: GPL-3.0-or-later
package main

var welcomePage = `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>HistoryTracers Viewer</title></head>
<body style="margin:0;font-family:verdana,arial,helvetica;display:flex;justify-content:center;align-items:center;height:100vh;background:#f0f0f0">
<div style="text-align:center;padding:40px;background:#fff;border-radius:12px;box-shadow:0 4px 20px rgba(0,0,0,0.15)">
<h2>HistoryTracers Viewer</h2>
<p id="msg">No content directory was found.</p>
<p><button onclick="closeWin()" style="padding:10px 24px;font-size:1em;cursor:pointer;border-radius:6px;border:1px solid #999;background:#e8e8e8">Close</button></p>
</div>
<script>
var loc=window.__ht_lang||navigator.language||'en-US';
var L={};
L['pt-BR']={msg:'Diret\u00f3rio de conte\u00fado n\u00e3o encontrado.',close:'Fechar'};
L['pt']=L['pt-BR'];
L['es-ES']={msg:'No se encontr\u00f3 el directorio de contenido.',close:'Cerrar'};
L['es']=L['es-ES'];
L['en-US']={msg:'No content directory was found.',close:'Close'};
L['en']=L['en-US'];
var l=L[loc]||L[loc.substring(0,2)]||L['en-US'];
document.getElementById('msg').textContent=l.msg;
document.querySelector('button').textContent=l.close;
document.addEventListener('keydown',function(e){if((e.altKey&&(e.key==='F4'||e.keyCode===115))||(e.ctrlKey&&!e.altKey&&!e.shiftKey&&!e.metaKey&&(e.key==='q'||e.key==='Q'||e.keyCode===81))){e.preventDefault();closeWindow()}});
function closeWin(){closeWindow()}
</script>
</body>
</html>`

var addressBarJS = `
(function(){
	(function(){
		try{var _ht_ss=sessionStorage.__ht_token;if(_ht_ss)window.__ht_token=_ht_ss}catch(e){}
		try{sessionStorage.__ht_token=window.__ht_token}catch(e){}
		// Plain document navigations to /api/* (history, favorites, options,
		// dev, print preview) cannot set headers. They are authenticated by
		// the server's viewer-origin check: the browser attaches
		// Origin/Referer carrying the initiating page's host:port, which a
		// page served from another loopback port cannot fake, and a typed
		// URL with no referrer is refused — so copied /api URLs stay locked.
		// The injected header token stays the credential for requests
		// JavaScript can annotate; it never reaches an external browser.
		if(window.__ht_dev||window.location.pathname==='/api/dev/page'||window.location.pathname==='/api/history/page'||window.location.pathname==='/api/favorites/page')return;
		window.__ht_dev=true;
		var _ce=console.error;
		console.error=function(){
			try{_ce.apply(console,arguments);var msg=Array.prototype.join.call(arguments,' ');if(_htShouldIgnore(msg,window.location.href)) return;var tk=_htToken();var hdr={'Content-Type':'application/x-www-form-urlencoded'};if(tk)hdr['X-HT-Token']=tk;fetch('/api/dev/log',{method:'POST',headers:hdr,body:'type=error&message='+encodeURIComponent(msg)+'&url='+encodeURIComponent(window.location.href)+'&time='+Date.now()}).catch(function(){})}catch(e){}
		};
		window.addEventListener('error',function(e){
			try{var m=String(e.message||e.error||'');if(_htShouldIgnore(m,window.location.href)) return;var tk=_htToken();var hdr={'Content-Type':'application/x-www-form-urlencoded'};if(tk)hdr['X-HT-Token']=tk;fetch('/api/dev/log',{method:'POST',headers:hdr,body:'type=error&message='+encodeURIComponent(m)+'&url='+encodeURIComponent(window.location.href)+'&time='+Date.now()}).catch(function(){})}catch(ex){}
		});
		window.addEventListener('unhandledrejection',function(e){
			try{var msg=e.reason&&e.reason.message||String(e.reason||'');if(_htShouldIgnore(msg,window.location.href)) return;var tk=_htToken();var hdr={'Content-Type':'application/x-www-form-urlencoded'};if(tk)hdr['X-HT-Token']=tk;fetch('/api/dev/log',{method:'POST',headers:hdr,body:'type=error&message='+encodeURIComponent(msg)+'&url='+encodeURIComponent(window.location.href)+'&time='+Date.now()}).catch(function(){})}catch(ex){}
		});
		function _htToken(){var t=window.__ht_token;if(!t)try{t=parent.__ht_token}catch(e){}if(!t)try{t=sessionStorage.__ht_token}catch(e){}return t||''}
		function _htSetToken(v){window.__ht_token=v;try{sessionStorage.__ht_token=v}catch(e){}try{if(parent&&parent.__ht_token!==undefined)parent.__ht_token=v}catch(e){}}
		function _htShouldIgnore(msg,url){ try{ if(!msg) return false; if(msg.indexOf('Cannot define multiple custom elements')>=0) return true; if(msg.indexOf('ia-sentry')>=0) return true; if(msg.indexOf('donation-banner')>=0) return true; if(msg.indexOf('SoundManager')>=0) return true; if(msg.indexOf('NotSupportedError')>=0) return true; if(url&&url.indexOf('archive.org')>=0) return true; if(window.location.href.indexOf('archive.org')>=0 && msg.indexOf('custom elements')>=0) return true; }catch(e){} return false; }
		var _of=window.fetch;
		window.fetch=function(){
			var a=arguments,url=a[0] instanceof Request?a[0].url:String(a[0]);
			if(url.indexOf('/api/dev/')>=0)return _of.apply(this,a);
			var m=a[1]&&a[1].method?a[1].method:'GET',st=Date.now(),tk=_htToken();
			if(m==='POST'&&typeof url==='string'&&url.indexOf('/api/')===0&&tk){
				if(!a[1])a[1]={};
				if(!a[1].headers)a[1].headers={};
				if(typeof Headers!=='undefined'&&a[1].headers instanceof Headers)a[1].headers.set('X-HT-Token',tk);
				else a[1].headers['X-HT-Token']=tk;
			}
			return _of.apply(this,a).then(function(r){
				try{var nt=r.headers.get('X-HT-Next-Token');if(nt)_htSetToken(nt)}catch(e){}
				try{if(url.indexOf('archive.org')>=0) throw 0;fetch('/api/dev/log',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','X-HT-Token':_htToken()},body:'type=network&url='+encodeURIComponent(url)+'&method='+encodeURIComponent(m)+'&status='+r.status+'&duration='+(Date.now()-st)+'&time='+st}).catch(function(){})}catch(e){}
				return r;
			}).catch(function(err){
				try{if(url.indexOf('archive.org')>=0) throw 0;fetch('/api/dev/log',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','X-HT-Token':_htToken()},body:'type=network&url='+encodeURIComponent(url)+'&method='+encodeURIComponent(m)+'&status=0&duration='+(Date.now()-st)+'&message='+encodeURIComponent(err.message)+'&time='+st}).catch(function(){})}catch(e){}
				throw err;
			});
		};
		var _OX=window.XMLHttpRequest;
		window.XMLHttpRequest=function(){
			var x=new _OX(),_op=x.open;
			x.open=function(m,u){
				x._du=u;x._dm=m;x._ds=Date.now();
				var r=_op.apply(x,arguments);
				var tk=_htToken();
				if(m==='POST'&&typeof u==='string'&&u.indexOf('/api/')===0&&tk){
					try{x.setRequestHeader('X-HT-Token',tk)}catch(e){}
				}
				return r;
			};
			var _sd=x.send;
			x.send=function(){
				x._ds=Date.now();
				var st=Date.now(),su=x._du,sm=x._dm;
				x.addEventListener('loadend',function(){
					try{var nt=x.getResponseHeader('X-HT-Next-Token');if(nt)_htSetToken(nt)}catch(e){}
					try{if(su&&su.indexOf('/api/dev/')<0&&su.indexOf('archive.org')<0)fetch('/api/dev/log',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','X-HT-Token':_htToken()},body:'type=network&url='+encodeURIComponent(su)+'&method='+encodeURIComponent(sm||'GET')+'&status='+(x.status||0)+'&duration='+(Date.now()-st)+'&time='+st}).catch(function(){})}catch(e){}
				});
				return _sd.apply(x,arguments);
			};
			return x;
		};
	})();
	try{window.htLocalImgSrc=true;window.__ht_localImgSrc=true;}catch(e){}
	// Offsets mirror the page layout (src/css/ht_common.css) for the top-level
	// viewer window only: our fixed banner and menu button sit just below
	// the viewer chrome (BAR_H) and the side panel docks directly under our
	// banner (BAR_H + 1.5em + 20px). Content needs no extra padding: the viewer reserves chrome
	// space with body margin and the page pads below its own banner. The
	// calendar icon wrapper keeps its icon size regardless of the
	// invisible native select overlay.
	function __htViewerFixCSS(BAR_H){return '.top-bar{top:'+BAR_H+'px!important}.hamburger{top:'+BAR_H+'px!important}.side-bar{top:'+BAR_H+'px!important}.right-sources{top:calc('+BAR_H+'px + 1.5em + 20px)!important;bottom:0!important;height:auto!important}.ht-layout .top-bar .ht-cal-wrap{flex-shrink:0!important}.ht-layout .top-bar .ht-font-wrap{flex-shrink:0!important}';}
	if(window!==window.top){
		// Inside iframe below the viewer chrome: the page layout already
		// accounts for its own fixed header, so no offsets are needed here.
		try{window.htLocalImgSrc=true;}catch(e){}
		try{window.htLocalImgSrc=true;window.__ht_localImgSrc=true;}catch(e){}
		return;
	}
	// Alt+F4 is normally handled by the window manager, but in environments
	// without that binding (kiosk sessions, bare X servers) the key reaches the
	// web view and the app would stay open; Ctrl+Q is the usual "quit
	// application" shortcut and is never handled by the window manager. For
	// both, end the viewer explicitly.
	function __htQuitViewer(){
		try{ if(typeof closeWindow==='function'){ closeWindow(); return; } }catch(e){}
		try{ if(window.top && window.top!==window && typeof window.top.closeWindow==='function'){ window.top.closeWindow(); } }catch(e){}
	}
	// Alt+F4, or Ctrl+Q without other modifiers. e.code is not used for Q:
	// it names the physical key, which is "A" on AZERTY layouts.
	function __htIsQuitKey(e){
		if(!e) return false;
		if(e.altKey && (e.key==='F4' || e.keyCode===115)) return true;
		return !!(e.ctrlKey&&!e.altKey&&!e.shiftKey&&!e.metaKey&&(e.key==='q'||e.key==='Q'||e.keyCode===81));
	}
	// Auxiliary iframes (Dev panel, print preview) are not tabs, so their
	// keydown events never reach the handlers above. Attach the same Alt+F4 /
	// Ctrl+Q handling to each such document once it has loaded.
	function __htAttachAltF4(doc){
		try{
			if(!doc || doc.__htAltF4Attached) return;
			doc.__htAltF4Attached=true;
			doc.addEventListener('keydown', function(e){
				if(__htIsQuitKey(e)){
					e.preventDefault();
					e.stopPropagation();
					__htQuitViewer();
				}
			}, true);
		}catch(e){}
	}
	try{
		document.addEventListener('keydown', function(e){
			if(__htIsQuitKey(e)){
				e.preventDefault();
				e.stopPropagation();
				__htQuitViewer();
			}
		}, true);
	}catch(e){}
	function addBar(){
		try{window.htLocalImgSrc=true;window.__ht_localImgSrc=true;}catch(e){}
		if(!document.documentElement||!document.body){setTimeout(addBar,1);return}
		if(document.getElementById('__ht_addr'))return;
		var TAB_H=22,ADDR_H=48,BAR_H=ADDR_H+TAB_H;
		var loc='';
		try{var _lu2=new URL(window.location.href);loc=_lu2.searchParams.get('lang')||''}catch(e){}
		if(!loc)loc=window.__ht_lang||navigator.language||'en-US';
		var L={};
L['pt-BR']={main:'Principal',tab:'Aba',reloadTitle:'Recarregar p\u00e1gina (for\u00e7ado)',homeTitle:'P\u00e1gina inicial',prevTitle:'Voltar',nextTitle:'Avan\u00e7ar',firstStepsTitle:'Primeiros passos',gameTitle:'Jogos',atlasTitle:'Atlas',familyTitle:'Fam\u00edlia',menuTitle:'Menu',helpTitle:'Ajuda',exitTitle:'Sair',historyTitle:'Hist\u00f3rico',emptyTitle:'(vazio)',expandTitle:'Expandir Hist\u00f3rico',favBtnTitle:'Adicionar/Remover Favorito',favTitle:'Favoritos',favExpandTitle:'Expandir Favoritos',favEmpty:'(nenhum favorito)',devTitle:'Dev',debugTitle:'Depurador',editTitle:'Editar',copyUrlTitle:'Copiar URL',selectAllTitle:'Selecionar tudo',copyTextTitle:'Copiar texto',setHomeTitle:'Definir como P\u00e1gina Inicial',homeSaved:'P\u00e1gina inicial definida!',optionsTitle:'Op\u00e7\u00f5es',optionsLangLabel:'Idioma',optionsCalLabel:'Calend\u00e1rio',optionsRecreioLabel:'Recreio',optionsFontLabel:'Tamanho da letra',optionsListenLabel:'Porta',optionsHomeLabel:'P\u00e1gina inicial',err:'Erro',retryLabel:'Tentar novamente',cal_gregory:'Gregoriano',cal_hebrew:'Hebraico',cal_hispanic:'Hisp\u00e2nico',cal_islamic:'Isl\u00e2mico',cal_julian:'Juliano (Dias)',cal_mesoamerican:'Mesoamericano',cal_emesoamerican:'Mesoamericano (Est.)',cal_persian:'Persa',cal_french:'Rev. Francesa',cal_shaka:'Shaka',cal_chinese:'Chin\u00eas',cal_aymara:'Aimara',cal_mapuche:'Mapuche',cal_inca:'Inca',cal_javanese:'Javan\u00eas',cal_japanese:'Japon\u00eas',optionsApply:'Aplicar',printTitle:'Imprimir p\u00e1gina',printPreview:'Visualizar impress\u00e3o',closeLabel:'Fechar',printLabel:'Imprimir',openBrowser:'Abrir no navegador',openBrowserTitle:'Abrir a p\u00e1gina para impress\u00e3o no navegador do sistema',savePdf:'Salvar como PDF',savePdfTitle:'Salvar o conte\u00fado para impress\u00e3o como arquivo PDF',saving:'Salvando\u2026',pdfSaved:'PDF salvo em ',findPh:'Localizar...',findPrevT:'Anterior (Shift+Enter)',findNextT:'Pr\u00f3ximo (Enter)',findMatches:' resultados',findOf:' de '};
L['pt']=L['pt-BR'];
L['es-ES']={main:'Principal',tab:'Pesta\u00f1a',reloadTitle:'Recargar p\u00e1gina (forzado)',homeTitle:'P\u00e1gina de inicio',prevTitle:'Atr\u00e1s',nextTitle:'Adelante',firstStepsTitle:'Primeros pasos',gameTitle:'Juegos',atlasTitle:'Atlas',familyTitle:'Familia',menuTitle:'Men\u00fa',helpTitle:'Ayuda',exitTitle:'Salir',historyTitle:'Historial',emptyTitle:'(vac\u00edo)',expandTitle:'Expandir Historial',favBtnTitle:'Agregar/Quitar Favorito',favTitle:'Favoritos',favExpandTitle:'Expandir Favoritos',favEmpty:'(ning\u00fan favorito)',devTitle:'Dev',debugTitle:'Depurador',editTitle:'Editar',copyUrlTitle:'Copiar URL',selectAllTitle:'Seleccionar todo',copyTextTitle:'Copiar texto',setHomeTitle:'Establecer como P\u00e1gina de Inicio',homeSaved:'\u00a1P\u00e1gina de inicio establecida!',optionsTitle:'Opciones',optionsLangLabel:'Idioma',optionsCalLabel:'Calendario',optionsRecreioLabel:'Recreo',optionsFontLabel:'Tama\u00f1o de letra',optionsListenLabel:'Puerto',optionsHomeLabel:'P\u00e1gina de inicio',err:'Error',retryLabel:'Reintentar',cal_gregory:'Gregoriano',cal_hebrew:'Hebreo',cal_hispanic:'Hisp\u00e1nico',cal_islamic:'Isl\u00e2mico',cal_julian:'Juliano (D\u00edas)',cal_mesoamerican:'Mesoamericano',cal_emesoamerican:'Mesoamericano (Ext.)',cal_persian:'Persa',cal_french:'Rev. Francesa',cal_shaka:'Shaka',cal_chinese:'Chino',cal_aymara:'Aimara',cal_mapuche:'Mapuche',cal_inca:'Inca',cal_javanese:'Javan\u00e9s',cal_japanese:'Japon\u00e9s',optionsApply:'Aplicar',printTitle:'Imprimir p\u00e1gina',printPreview:'Vista previa de impresi\u00f3n',closeLabel:'Cerrar',printLabel:'Imprimir',openBrowser:'Abrir en el navegador',openBrowserTitle:'Abrir la p\u00e1gina imprimible en el navegador del sistema',savePdf:'Guardar como PDF',savePdfTitle:'Guardar el contenido imprimible como archivo PDF',saving:'Guardando\u2026',pdfSaved:'PDF guardado en ',findPh:'Buscar...',findPrevT:'Anterior (Shift+Enter)',findNextT:'Siguiente (Enter)',findMatches:' coincidencias',findOf:' de '};
L['es']=L['es-ES'];
L['en-US']={main:'Main',tab:'Tab',reloadTitle:'Reload page (hard)',homeTitle:'Home page',prevTitle:'Back',nextTitle:'Forward',firstStepsTitle:'First steps',gameTitle:'Games',atlasTitle:'Atlas',familyTitle:'Family',menuTitle:'Menu',helpTitle:'Help',exitTitle:'Exit',historyTitle:'History',emptyTitle:'(empty)',expandTitle:'Expand History',favBtnTitle:'Add/Remove Favorite',favTitle:'Favorites',favExpandTitle:'Expand Favorites',favEmpty:'(no favorites)',devTitle:'Dev',debugTitle:'Debug',editTitle:'Edit',copyUrlTitle:'Copy URL',selectAllTitle:'Select all',copyTextTitle:'Copy text',setHomeTitle:'Set as Home Page',homeSaved:'Home page set!',optionsTitle:'Options',optionsLangLabel:'Language',optionsCalLabel:'Calendar',optionsRecreioLabel:'Break',optionsFontLabel:'Letter size',optionsListenLabel:'Listen port',optionsHomeLabel:'Home page',err:'Error',retryLabel:'Retry',cal_gregory:'Gregorian',cal_hebrew:'Hebrew',cal_hispanic:'Hispanic',cal_islamic:'Islamic',cal_julian:'Julian (Days)',cal_mesoamerican:'Mesoamerican',cal_emesoamerican:'Mesoamerican (Ext.)',cal_persian:'Persian',cal_french:'French Rev.',cal_shaka:'Shaka',cal_chinese:'Chinese',cal_aymara:'Aymara',cal_mapuche:'Mapuche',cal_inca:'Inca',cal_javanese:'Javanese',cal_japanese:'Japanese',optionsApply:'Apply',printTitle:'Print page',printPreview:'Print preview',closeLabel:'Close',printLabel:'Print',openBrowser:'Open in browser',openBrowserTitle:'Open printable page in system browser for printing',savePdf:'Save as PDF',savePdfTitle:'Save the printable content as a PDF file',saving:'Saving\u2026',pdfSaved:'PDF saved to ',findPh:'Find...',findPrevT:'Previous (Shift+Enter)',findNextT:'Next (Enter)',findMatches:' matches',findOf:' of '};
L['en']=L['en-US'];
		var l=L[loc]||L[loc.substring(0,2)]||L['en-US'];
		var _lang='';
		try{_lang=document.querySelector('#site_language').value}catch(e){}
		if(!_lang){
			try{var _lu=new URL(window.location.href);_lang=_lu.searchParams.get('lang')||''}catch(e){}
			if(!_lang)_lang=window.__ht_lang||'';
		}
		var _cal='';
		try{_cal=document.querySelector('#site_calendar').value}catch(e){}
		if(!_cal){
			try{var _cu=new URL(window.location.href);_cal=_cu.searchParams.get('cal')||''}catch(e){}
			if(!_cal)_cal=window.__ht_cal||'';
		}
		var _recreio=window.__ht_recreio||'';
		if(!_recreio){
			try{var _ru=new URL(window.location.href);_recreio=_ru.searchParams.get('rec')||''}catch(e){}
		}
		if(_recreio){try{$('#site_recreio').val(_recreio)}catch(e){}}
		var _font=window.__ht_font||'';
		if(!_font){
			try{var _fu=new URL(window.location.href);_font=_fu.searchParams.get('font')||''}catch(e){}
		}
		if(_font!=='small'&&_font!=='default'&&_font!=='large')_font='';
		if(_font){try{$('#site_font_size').val(_font)}catch(e){}try{if(typeof htApplyFontSize==='function')htApplyFontSize(_font)}catch(e){}}
		// Latest drawing object (see htMultiplicationTableObjects): shared
		// links carry mtobj in the URL; the value baked at startup
		// (window.__ht_mtobj) is kept otherwise, exactly like the language.
		if(!window.__ht_mtobj){
			try{var _mu=new URL(window.location.href);window.__ht_mtobj=_mu.searchParams.get('mtobj')||''}catch(e){}
		}
		var _el=[];
		(function(){
			var x=new XMLHttpRequest();
			x.open('GET','/api/options',true);
			x.onload=function(){
				try{var d=JSON.parse(x.responseText);if(d&&typeof d==='object'){
					if(!_lang&&d.lang){_lang=d.lang;var nl=L[_lang]||L[_lang.substring(0,2)]||L['en-US'];l=nl;refreshLang()}
					if(!_cal&&d.cal){_cal=d.cal;refreshCal()}
					if(!_recreio&&d.recreio){_recreio=d.recreio;var rs=$('#site_recreio');if(rs.length)rs.val(_recreio);var ors=document.getElementById('__ht_opt_recreio');if(ors)ors.value=_recreio}
					if(!_font&&d.font&& (d.font==='small'||d.font==='default'||d.font==='large')){_font=d.font;var fs=$('#site_font_size');if(fs.length)fs.val(_font);try{if(typeof htApplyFontSize==='function')htApplyFontSize(_font)}catch(e){}var ofs=document.getElementById('__ht_opt_font');if(ofs)ofs.value=_font}
					// Drawing object: when the startup injection is missing
					// (e.g. first run before any choice), take it from the
					// options file and apply it to the rendered selectors.
					if(!window.__ht_mtobj&&d.mtobj){window.__ht_mtobj=String(d.mtobj);try{var _mts=document.querySelectorAll('select.mtDrawSelect');for(var _mi=0;_mi<_mts.length;_mi++){_mts[_mi].value=window.__ht_mtobj}}catch(e){}}
					if(d.port){var ol=document.getElementById('__ht_opt_listen');if(ol)ol.value=d.port}
				}}catch(e){}
			};
			x.send();
		})();
		function refreshLang(){
			var old=loc;
			loc=getLang()||window.__ht_lang||navigator.language||'en-US';
			var nl=L[loc]||L[loc.substring(0,2)]||L['en-US'];
			l=nl;
			for(var i=0;i<_el.length;i++){
				var e=_el[i];
				if(e.id==='__ht_home')e.title=l.homeTitle;
				else if(e.id==='__ht_rld')e.title=l.reloadTitle;
				else if(e.id==='__ht_prev')e.title=l.prevTitle||'Back';
				else if(e.id==='__ht_next')e.title=l.nextTitle||'Forward';
				else if(e.id==='__ht_firststeps')e.title=l.firstStepsTitle;
				else if(e.id==='__ht_game')e.title=l.gameTitle;
				else if(e.id==='__ht_atlas')e.title=l.atlasTitle;
				else if(e.id==='__ht_family')e.title=l.familyTitle;
				else if(e.id==='__ht_menu_btn')e.title=l.menuTitle;
				else if(e.id==='__ht_fav_btn')e.title=l.favBtnTitle;
				else if(e.id==='__ht_print_btn')e.title=l.printTitle||'Print';
				else if(e.id==='__ht_history_item'){if(e.firstChild)e.firstChild.textContent=l.historyTitle+'\u25B6'}
				else if(e.id==='__ht_fav_item'){if(e.firstChild)e.firstChild.textContent=l.favTitle+'\u25B6'}
				else if(e.id==='__ht_exit_item')e.textContent=l.exitTitle;
				else if(e.id==='__ht_dev_item'){if(e.firstChild)e.firstChild.textContent=l.devTitle+'\u25B6'}
				else if(e.id==='__ht_dbg_item')e.textContent=l.debugTitle;
				else if(e.id==='__ht_options_item'){if(e.firstChild)e.firstChild.textContent=l.optionsTitle+'\u25B6'}
				else if(e.id==='__ht_help_item')e.textContent=l.helpTitle;
			}
			var oll=document.getElementById('__ht_opt_lang_label');
			if(oll)oll.textContent=l.optionsLangLabel+':';
			var ocl=document.getElementById('__ht_opt_cal_label');
			if(ocl)ocl.textContent=l.optionsCalLabel+':';
			var orl=document.getElementById('__ht_opt_recreio_label');
			if(orl)orl.textContent=l.optionsRecreioLabel+':';
			var ofl=document.getElementById('__ht_opt_font_label');
			if(ofl)ofl.textContent=l.optionsFontLabel+':';
			var oln=document.getElementById('__ht_opt_listen_label');
			if(oln)oln.textContent=l.optionsListenLabel+':';
			var ohl=document.getElementById('__ht_opt_home_label');
			if(ohl)ohl.textContent=l.optionsHomeLabel+':';
			var oa=document.getElementById('__ht_opt_apply');
			if(oa)oa.textContent=l.optionsApply;
			var hs=document.getElementById('__ht_hist_sub');
			if(hs)hs.removeAttribute('data-loaded');
		}
		document.addEventListener('change',function(e){
			if(e.target&&e.target.id==='site_language')refreshLang();
			if(e.target&&e.target.id==='site_calendar')refreshCal();
			if(e.target&&e.target.id==='__ht_opt_recreio'){var rs=$('#site_recreio');if(rs.length)rs.val(e.target.value)}
			if(e.target&&e.target.id==='site_recreio'){var ors=document.getElementById('__ht_opt_recreio');if(ors)ors.value=e.target.value}
			if(e.target&&e.target.id==='__ht_opt_font'){var fs=$('#site_font_size');if(fs.length)fs.val(e.target.value);try{if(typeof htApplyFontSize==='function')htApplyFontSize(e.target.value)}catch(x){}}
			if(e.target&&e.target.id==='site_font_size'){var ofs=document.getElementById('__ht_opt_font');if(ofs)ofs.value=e.target.value;try{if(typeof htApplyFontSize==='function')htApplyFontSize(e.target.value)}catch(x){}}
		});
		function getLang(){
			try{var s=$('#site_language');if(s.length)return s.val()}catch(e){}
			return _lang;
		}
		function getCal(){
			try{var s=$('#site_calendar');if(s.length)return s.val()}catch(e){}
			return _cal;
		}
		function getRecreio(){
			try{var s=$('#site_recreio');if(s.length)return s.val()}catch(e){}
			return _recreio||'30';
		}
		function getFont(){
			try{var s=$('#site_font_size');if(s.length)return s.val()}catch(e){}
			return _font||'default';
		}
		function recordHistory(urlParam, title){
			try{
				var u=new URL(urlParam,window.location.origin);
				var p=u.searchParams.get('page');
				if(!p)return;
				var a=u.searchParams.get('arg')||'';
				var pp=u.searchParams.get('people')||'';
				var pid=u.searchParams.get('person_id')||'';
				var cl=u.searchParams.get('cal')||getCal()||'';
				var t=title||'';
				setTimeout(function(){
					var tt=t||document.title||'';
					try{fetch('/api/history/add',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded'},body:'page='+encodeURIComponent(p)+'&arg='+encodeURIComponent(a)+'&people='+encodeURIComponent(pp)+'&person_id='+encodeURIComponent(pid)+'&title='+encodeURIComponent(tt)+'&lang='+encodeURIComponent(getLang())+'&cal='+encodeURIComponent(cl)})}catch(e2){}
				},800);
			}catch(e){}
		}
		// URL of a viewer page (history, favorites, options) for the current
		// language and calendar; either parameter may be empty.
		function apiPageURL(path){
			var u=new URL(window.location.origin+path);
			var gl=getLang(),gc=getCal();
			if(gl)u.searchParams.set('lang',gl);
			if(gc)u.searchParams.set('cal',gc);
			return u.toString();
		}
		function refreshCal(){
			var hs=document.getElementById('__ht_hist_sub');
			if(hs)hs.removeAttribute('data-loaded');
			var fs=document.getElementById('__ht_fav_sub');
			if(fs)fs.removeAttribute('data-loaded');
		}
		var s=document.createElement('style');
		s.id='__ht_style';
		s.textContent=__htViewerFixCSS(BAR_H);
		document.documentElement.appendChild(s);
		var b=document.createElement('div');
		b.id='__ht_addr';
		b.style.cssText='position:fixed;top:0;left:0;right:0;height:'+ADDR_H+'px;background:#f5f5f5;border-bottom:1px solid #999;z-index:2147483647;display:flex;align-items:center;padding:0 2px;font:10px/1 sans-serif;overflow:hidden;';
		var h=document.createElement('button');
		h.id='__ht_home';
		h.textContent='⌂';
		h.title=l.homeTitle;
		h.style.cssText='border:none;background:transparent;cursor:pointer;font:bold 48px/1 monospace;padding:0 5px;color:#555;';
		h.onclick=function(){var g=getLang(),c=getCal(),r=getRecreio(),f=getFont(),u=new URL(location.origin+'/index.html');if(g)u.searchParams.set('lang',g);if(c)u.searchParams.set('cal',c);if(r)u.searchParams.set('rec',r);if(f)u.searchParams.set('font',f);location.href=u.toString()};
		_el.push(h);
		b.appendChild(h);
		var r=document.createElement('button');
		r.id='__ht_rld';
		r.textContent='⟳';
		r.title=l.reloadTitle;
		r.style.cssText='border:none;background:transparent;cursor:pointer;font:bold 44px/1 monospace;padding:0 5px;color:#555;transform:translateY(3px);display:inline-block;';
		r.onclick=function(){var g=getLang(),c=getCal(),r=getRecreio(),f=getFont(),u=new URL(window.location.href);if(g)u.searchParams.set('lang',g);if(c)u.searchParams.set('cal',c);if(r)u.searchParams.set('rec',r);if(f)u.searchParams.set('font',f);location.href=u.toString()};
		_el.push(r);
		b.appendChild(r);
		var prevBtn=document.createElement('button');
		prevBtn.id='__ht_prev';
		prevBtn.textContent='\u25C0';
		prevBtn.title=l.prevTitle||'Back';
		prevBtn.style.cssText='border:none;background:transparent;cursor:pointer;font:bold 44px/1 monospace;padding:0 5px;color:#555;opacity:0.4;';
		prevBtn.disabled=true;
		prevBtn.onclick=function(){ goPrev(); };
		_el.push(prevBtn);
		b.appendChild(prevBtn);
		var nextBtn=document.createElement('button');
		nextBtn.id='__ht_next';
		nextBtn.textContent='\u25B6';
		nextBtn.title=l.nextTitle||'Forward';
		nextBtn.style.cssText='border:none;background:transparent;cursor:pointer;font:bold 44px/1 monospace;padding:0 5px;color:#555;opacity:0.4;';
		nextBtn.disabled=true;
		nextBtn.onclick=function(){ goNext(); };
		_el.push(nextBtn);
		b.appendChild(nextBtn);
		var sep=document.createElement('div');
		sep.style.cssText='width:1px;height:16px;background:#999;margin:0 4px;flex-shrink:0;';
		b.appendChild(sep);
		function navBtn(id,symbol,title,url){
			var btn=document.createElement('button');
			btn.id=id;
			btn.textContent=symbol;
			btn.title=title;
			btn.style.cssText='border:none;background:transparent;cursor:pointer;font:24px/1 monospace;padding:0 5px;color:#555;';
			btn.onclick=function(){var g=getLang(),c=getCal(),r=getRecreio(),f=getFont(),u=location.origin+'/'+url;if(g)u+='&lang='+encodeURIComponent(g);if(c)u+='&cal='+encodeURIComponent(c);if(r)u+='&rec='+encodeURIComponent(r);if(f)u+='&font='+encodeURIComponent(f);location.href=u};
			_el.push(btn);
			b.appendChild(btn);
		}
		navBtn('__ht_firststeps','\uD83D\uDC63',l.firstStepsTitle,'index.html?page=first_steps_menu');
		navBtn('__ht_game','\uD83C\uDFAE',l.gameTitle,'index.html?page=online_games');
		navBtn('__ht_atlas','\uD83C\uDF0D',l.atlasTitle,'index.html?page=atlas');
		navBtn('__ht_family','\uD83C\uDF33',l.familyTitle,'index.html?page=families');
		var sepPrint=document.createElement('div');
		sepPrint.style.cssText='width:1px;height:16px;background:#999;margin:0 4px;flex-shrink:0;';
		b.appendChild(sepPrint);
		// Direct print button for viewer top bar - prints current page the user is viewing.
		// This bypasses the page's own window.open/window.print which is unreliable in webview.
		function viewerPrintCurrentPage(){
			try{
				var isIframe = active!==0 && tabs[active] && tabs[active].iframe;
				var doc = isIframe ? tabs[active].iframe.contentDocument : document;
				var win = isIframe ? tabs[active].iframe.contentWindow : window;
				if(!doc) doc=document;
				if(!win) win=window;
				// Build printable HTML directly (do not delegate to iframe htPrintContent).
				// Delegating to win.htPrintContent loses user gesture (popup blocked) when the
				// viewer invokes it from the top bar. The direct path uses fetch+openTab without
				// requiring window.open, so it is not blocked by popup blockers.
				// Fallback: build printable HTML from visible elements
				var header='', body='', sources='', headerStyle='';
				try{
					var h=doc.querySelector('#header');
					if(h){
						header=h.innerHTML;
						try{
							var cs=(win||window).getComputedStyle(h);
							headerStyle='font-size:'+cs.fontSize+';font-weight:'+cs.fontWeight+';font-family:'+cs.fontFamily+';';
						}catch(e){}
					} else header=doc.title||'';
				}catch(e){}
				try{ var bEl=doc.querySelector('#page_data'); if(!bEl) bEl=doc.querySelector('#main_page_data'); if(bEl) body=bEl.innerHTML; }catch(e){}
				if(!body){
					try{ body=doc.body.innerHTML; }catch(e){}
				}
				try{ var sEl=doc.querySelector('.right-sources'); if(sEl) sources=sEl.innerHTML; }catch(e){}
				// Also try to capture sources from maps if page has them - include as fallback
				if(!sources){
					try{ var rs=doc.querySelector('#tree-source'); if(rs) sources+='<div>'+rs.innerHTML+'</div>'; }catch(e){}
					try{ var rr=doc.querySelector('#tree-ref'); if(rr) sources+='<div>'+rr.innerHTML+'</div>'; }catch(e){}
				}
				// Use shared builder from ht_common.js when available, fallback to inline template
				var printDoc;
				try{
					if(win.htBuildPrintDocument && typeof win.htBuildPrintDocument==='function'){
						printDoc = win.htBuildPrintDocument(header, body, sources, headerStyle);
					} else if(window.htBuildPrintDocument && typeof window.htBuildPrintDocument==='function'){
						printDoc = window.htBuildPrintDocument(header, body, sources, headerStyle);
					} else throw new Error('no builder');
				}catch(e){
					var fix=function(html){
						try{
							var tmp=document.createElement('div');
							tmp.innerHTML=html;
							// Keep QR code in print with same size as screen (10% for #htPixQRCode, 25% for side), remove other right-side content
							tmp.querySelectorAll('.top-bar-right, #top-bar-right, [class*="top-bar-right"]').forEach(function(el){
								var qrSide=el.querySelector('#htPixSideQRCode');
								if(qrSide){
									Array.from(el.children).forEach(function(child){
										if(child!==qrSide && !child.contains(qrSide) && !child.querySelector('#htPixSideQRCode')) child.remove();
									});
									var qrImg=qrSide.querySelector('img');
									if(qrImg){ qrImg.setAttribute('width','25%'); qrImg.style.width='25%'; qrImg.style.maxWidth='25%'; }
								} else el.remove();
							});
							tmp.querySelectorAll('#htPixQRCode img').forEach(function(img){ img.setAttribute('width','10%'); img.style.width='10%'; img.style.maxWidth='10%'; });
							var imgs=tmp.querySelectorAll('img');
							for(var i=0;i<imgs.length;i++){
								var img=imgs[i];
								var src=img.getAttribute('src')||'';
								var isViewerHidden=false;
								if(src && !src.startsWith('http') && !src.startsWith('data:') && !src.startsWith('blob:')){
									if(src.startsWith('/')) src=window.location.origin+src;
									else src=window.location.origin+'/'+src.replace(/^\//,'');
									img.setAttribute('src',src);
								}else if(src && src.indexOf('https://www.historytracers.org/')===0){
									img.setAttribute('src', src.replace('https://www.historytracers.org/', window.location.origin+'/'));
									isViewerHidden=true;
								}
								if(isViewerHidden){
									try{ if(img.style.visibility==='hidden') img.style.visibility='visible'; if(img.style.display==='none' && !img.hasAttribute('hidden')) img.style.display=''; }catch(e){}
								}
							}
							return tmp.innerHTML;
						}catch(e){return html;}
					};
					var fh=fix(header);
					var fb=fix(body);
					var fs=fix(sources);
					function escapeHtmlAttr(s){return String(s).replace(/&/g,'&amp;').replace(/"/g,'&quot;').replace(/'/g,'&#39;').replace(/</g,'&lt;').replace(/>/g,'&gt;');}
					var headerHtml = headerStyle ? '<div class="print-header" style="'+escapeHtmlAttr(headerStyle)+'text-align:center;margin-bottom:20px;">'+fh+'</div>' : '<h1>'+fh+'</h1>';
					printDoc = '<!DOCTYPE html><html><head><meta charset="utf-8"><base href="'+window.location.origin+'/"><link rel="stylesheet" href="'+window.location.origin+'/css/ht_common.css"><link rel="stylesheet" href="'+window.location.origin+'/css/ht_math.css"><link rel="stylesheet" href="'+window.location.origin+'/css/fa_6_5_2.min.css"><title>'+(doc.title||'Print')+'</title><style>body{font-family:Arial,sans-serif;line-height:1.6;margin:20px}.print-header{text-align:center;margin-bottom:20px;}h1{text-align:center;margin-bottom:20px}.cited-text{margin-top:30px;border-top:1px solid #ccc;padding-top:15px}#htPixQRCode,#htPixSideQRCode{display:block!important;visibility:visible!important;text-align:center;}#htPixQRCode img{width:10%!important;max-width:10%!important;height:auto!important;}#htPixSideQRCode img{width:25%!important;max-width:25%!important;height:auto!important;}.top-bar-right > *:not(#htPixSideQRCode):not(:has(#htPixSideQRCode)),#top-bar-right > *:not(#htPixSideQRCode){display:none!important;}i[class*="fa-"],span[class*="fa-"],i.fa-brands,i.fa-solid,span.fa-brands{visibility:visible!important;display:inline-block!important;font-style:normal!important;-webkit-print-color-adjust:exact!important;print-color-adjust:exact!important;}img{visibility:visible!important;height:auto;max-width:100%;break-inside:avoid;}#htPixQRCode img,#htPixSideQRCode img{break-inside:avoid;}@media print{body{margin:0}}</style></head><body class="ht-print-doc">'+headerHtml+'<div>'+fb+'</div><div class="cited-text">'+fs+'</div><script>window.__ht_printGuard=false;function __ht_doPrint(){if(window.__ht_printGuard) return; window.__ht_printGuard=true; try{window.focus();}catch(e){} try{window.print();}catch(e){}}window.addEventListener(\'load\',function(){setTimeout(__ht_doPrint,500);});setTimeout(function(){if(document.readyState===\'complete\'){__ht_doPrint();}},900);</scr'+'ipt></body></html>';
				}
				// For viewer, try popup preview first (supports native Print and Print to File),
				// fallback to tab preview if popup blocked or fails.
				try{
					var pw=null;
					try{ pw=window.open('', 'PRINT', 'height=600,width=800'); }catch(e){ pw=null; }
					if(pw && !pw.closed && pw.document){
						try{ pw.document.write(printDoc); pw.document.close(); return; }catch(e){
							try{ if(pw && !pw.closed) pw.close(); }catch(e2){}
						}
					}
				}catch(e){}
				// Fallback: server-side store + tab preview
				var tk=_htToken();
				var hdr={'Content-Type':'text/html'};
				if(tk) hdr['X-HT-Token']=tk;
				fetch('/api/print/store',{method:'POST',headers:hdr,body:printDoc}).then(function(r){
					if(!r.ok) throw new Error('store failed '+r.status);
					return r.text();
				}).then(function(p){
					var fullUrl=window.location.origin+p;
					// Open as viewer tab preview (viewer screen printing, no external browser)
					try{ openTab(fullUrl); }catch(e){}
				}).catch(function(err){
					console.error('Viewer print failed',err);
					// Last resort: try native window.print
					try{ if(isIframe) win.print(); else window.print(); }catch(e2){}
				});
			}catch(err){
				console.error('viewerPrintCurrentPage error',err);
				try{ window.print(); }catch(e){}
			}
		}
		var printBtn=document.createElement('button');
		printBtn.id='__ht_print_btn';
		printBtn.textContent='\uD83D\uDDA8';
		printBtn.title=l.printTitle||'Print';
		printBtn.style.cssText='border:none;background:transparent;cursor:pointer;font:bold 28.8px/1 monospace;padding:0 5px;color:#555;';
		printBtn.onclick=function(){ viewerPrintCurrentPage(); };
		_el.push(printBtn);
		b.appendChild(printBtn);
		var sep2=document.createElement('div');
		sep2.style.cssText='width:1px;height:16px;background:#999;margin:0 4px;flex-shrink:0;';
		b.appendChild(sep2);
		var u=document.createElement('input');
		u.id='__ht_url';
		u.type='text';
		u.readOnly=true;
		u.value=window.location.href;
		u.style.cssText='flex:1;min-width:0;border:none;padding:0 4px;font:14px/1 monospace;background:transparent;color:#333;outline:none;box-sizing:border-box;text-overflow:ellipsis;overflow:hidden;';
		b.appendChild(u);
		var favBtn=document.createElement('button');
		favBtn.id='__ht_fav_btn';
		favBtn.textContent='\u2606';
		favBtn.title=l.favBtnTitle;
		favBtn.style.cssText='border:none;background:transparent;cursor:pointer;font:20px/1 monospace;padding:0 6px;color:#d4a017;';
		favBtn.onclick=function(){
			var curUrl=tabs[active]?tabs[active].url:window.location.href;
			var p=(new URL(curUrl)).searchParams.get('page')||'';
			var a=(new URL(curUrl)).searchParams.get('arg')||'';
			var pp=(new URL(curUrl)).searchParams.get('people')||'';
			var ft='';
			try{ft=__ht_findGetActiveDoc().title||''}catch(ex){ft=document.title||''}
			var toggled=false;
			fetch('/api/favorites/add',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded'},body:'page='+encodeURIComponent(p)+'&arg='+encodeURIComponent(a)+'&people='+encodeURIComponent(pp)+'&title='+encodeURIComponent(ft)+'&lang='+encodeURIComponent(getLang())+'&cal='+encodeURIComponent(getCal())}).then(function(r){
				if(!r.ok){showBanner(l.err+' '+r.status);return}
				toggled=true;
				var fs=document.getElementById('__ht_fav_sub');
				if(fs)fs.removeAttribute('data-loaded');
				// Show the stored state instead of flipping the star blindly.
				return checkFavStar(curUrl,true);
			}).catch(function(err){
				if(toggled){
					// The toggle was saved; only the state refresh failed, so offer
					// a retry that reads the saved state without posting again.
					showFavRetry(l.err+': '+(err&&err.message||''),curUrl);
				}else{
					showBanner(l.err);
				}
			});
		};
		_el.push(favBtn);
		b.appendChild(favBtn);
		var _favGen=0;
		function checkFavStar(url,propagate){
			var u=url||window.location.href;
			var gen=++_favGen;
			var p=(new URL(u)).searchParams.get('page')||'';
			var a=(new URL(u)).searchParams.get('arg')||'';
			var pp=(new URL(u)).searchParams.get('people')||'';
			var key=p+'|'+a+'|'+pp;
			var pr=fetch('/api/favorites/list').then(function(r){
				if(!r.ok)throw new Error('HTTP '+r.status);
				return r.json();
			}).then(function(entries){
				if(gen!==_favGen)return;
				entries=entries||[];
				var starred=false;
				for(var i=0;i<entries.length;i++){
					var e=entries[i];
					if(e.page+'|'+(e.arg||'')+'|'+(e.people||'')===key){starred=true;break}
				}
				var fb=document.getElementById('__ht_fav_btn');
				if(fb)fb.textContent=starred?'\u2605':'\u2606';
			});
			// Ordinary refresh callers stay silent; the toggle handler opts in to
			// error propagation so it can show the retry banner.
			if(!propagate)pr.catch(function(){});
			return pr;
		}
		setTimeout(checkFavStar,100);
		var menuBtn=document.createElement('button');
		menuBtn.id='__ht_menu_btn';
		menuBtn.textContent='\u22EE';
		menuBtn.title=l.menuTitle;
		menuBtn.style.cssText='border:none;background:transparent;cursor:pointer;font:bold 20px/1 monospace;padding:0 8px;color:#555;margin-left:auto;';
		_el.push(menuBtn);
		b.appendChild(menuBtn);
		var menuDrop=document.createElement('div');
		menuDrop.id='__ht_menu_drop';
		menuDrop.style.cssText='position:fixed;display:none;background:#fff;border:1px solid #999;border-radius:4px;box-shadow:0 2px 8px rgba(0,0,0,0.2);z-index:2147483647;min-width:120px;right:4px;padding:4px 0;';
		document.documentElement.appendChild(menuDrop);
		var historyItem=document.createElement('div');
		historyItem.id='__ht_history_item';
		historyItem.style.cssText='position:relative;display:block;padding:6px 16px;text-decoration:none;color:#333;font:14px/1.4 sans-serif;cursor:pointer;';
		historyItem.textContent=l.historyTitle+'\u25B6';
		_el.push(historyItem);
		menuDrop.appendChild(historyItem);
		var histSub=document.createElement('div');
		histSub.id='__ht_hist_sub';
		histSub.style.cssText='position:absolute;display:none;right:100%;left:auto;top:0;background:#fff;border:1px solid #999;border-radius:4px;box-shadow:0 2px 8px rgba(0,0,0,0.2);z-index:2147483647;min-width:160px;padding:4px 0;white-space:nowrap;';
		historyItem.appendChild(histSub);
		histSub.onclick=function(e){
			var link=e.target.closest('a');
			if(!link)return;
			e.preventDefault();
			histSub.style.display='none';menuDrop.style.display='none';
			openTab(link.href);
			delete histSub.dataset.loaded;
		};
		historyItem.onmouseenter=function(){
			this.style.background='#e8e8e8';
			histSub.style.display='block';
			if(!histSub.dataset.loaded){
				histSub.dataset.loaded='1';
				fetch('/api/history/list').then(function(r){return r.json()}).then(function(entries){
					histSub.innerHTML='';
					if(!entries||entries.length===0){
						var e=document.createElement('div');
						e.style.cssText='padding:6px 16px;color:#999;font:13px/1.4 sans-serif;font-style:italic;';
						e.textContent=l.emptyTitle;
						histSub.appendChild(e);
						return;
					}
					for(var i=0;i<entries.length&&i<10;i++){
						var e=entries[i];
						var div=document.createElement('div');
						div.style.cssText='padding:0 16px;';
					var a=document.createElement('a');
					var href=window.location.origin+'/index.html?page='+encodeURIComponent(e.page);
					if(e.arg)href+='&arg='+encodeURIComponent(e.arg);
					if(e.people)href+='&people='+encodeURIComponent(e.people);
					if(e.lang)href+='&lang='+encodeURIComponent(e.lang);
					if(e.cal)href+='&cal='+encodeURIComponent(e.cal);
						a.href=href;
						var label=e.title||e.page;
						if(!e.title){
							if(e.arg&&e.page!=='families'){label=e.arg.substring(0,24);if(e.arg.length>24)label+='\u2026'}
							else if(e.people){label=e.people.substring(0,24);if(e.people.length>24)label+='\u2026'}
						}
						a.textContent=label;
						a.style.cssText='display:block;text-decoration:none;color:#333;font:13px/1.4 sans-serif;cursor:pointer;overflow:hidden;text-overflow:ellipsis;';
						a.onmouseover=function(){this.style.background='#e8e8e8'};
						a.onmouseout=function(){this.style.background='transparent'};
						div.appendChild(a);
						if(e.time){
							var ts=document.createElement('span');
							try{ts.textContent=window.htConvertDate(getCal(),getLang(),e.time)}catch(ex){try{ts.textContent=new Date(e.time*1000).toLocaleString(getLang())}catch(ex2){ts.textContent=''}}
							ts.style.cssText='display:block;font:10px/1.2 sans-serif;color:#999;padding:0 0 2px 0;';
							div.appendChild(ts);
						}
						histSub.appendChild(div);
					}
					var sepEx=document.createElement('div');
					sepEx.style.cssText='height:1px;background:#ddd;margin:4px 0;';
					histSub.appendChild(sepEx);
					var exLink=document.createElement('a');
					exLink.href='#';
					exLink.textContent=l.expandTitle||'Expand History';
					exLink.style.cssText='display:block;padding:6px 16px;text-decoration:none;color:#333;font:13px/1.4 sans-serif;cursor:pointer;';
					exLink.onmouseover=function(){this.style.background='#e8e8e8'};
					exLink.onmouseout=function(){this.style.background='transparent'};
					exLink.onclick=function(e){e.preventDefault();e.stopPropagation();histSub.style.display='none';menuDrop.style.display='none';openTab(apiPageURL('/api/history/page'))};
					histSub.appendChild(exLink);
				}).catch(function(){});
			}
		};
		historyItem.onmouseleave=function(){
			this.style.background='transparent';
			setTimeout(function(){if(!histSub.matches(':hover'))histSub.style.display='none'},100);
		};
		histSub.onmouseleave=function(){this.style.display='none'};
		var favItem=document.createElement('div');
		favItem.id='__ht_fav_item';
		favItem.style.cssText='position:relative;display:block;padding:6px 16px;text-decoration:none;color:#333;font:14px/1.4 sans-serif;cursor:pointer;';
		favItem.textContent=l.favTitle+'\u25B6';
		_el.push(favItem);
		menuDrop.appendChild(favItem);
		var favSub=document.createElement('div');
		favSub.id='__ht_fav_sub';
		favSub.style.cssText='position:absolute;display:none;right:100%;left:auto;top:0;background:#fff;border:1px solid #999;border-radius:4px;box-shadow:0 2px 8px rgba(0,0,0,0.2);z-index:2147483647;min-width:160px;padding:4px 0;white-space:nowrap;';
		favItem.appendChild(favSub);
		favSub.onclick=function(e){
			var link=e.target.closest('a');
			if(!link)return;
			e.preventDefault();
			favSub.style.display='none';menuDrop.style.display='none';
			openTab(link.href);
		};
		favItem.onmouseenter=function(){
			this.style.background='#e8e8e8';
			favSub.style.display='block';
			if(!favSub.dataset.loaded){
				favSub.dataset.loaded='1';
				fetch('/api/favorites/list').then(function(r){return r.json()}).then(function(entries){
					favSub.innerHTML='';
					if(!entries||entries.length===0){
						var e=document.createElement('div');
						e.style.cssText='padding:6px 16px;color:#999;font:13px/1.4 sans-serif;font-style:italic;';
						e.textContent=l.favEmpty;
						favSub.appendChild(e);
						return;
					}
					for(var i=0;i<entries.length;i++){
						var e=entries[i];
						var div=document.createElement('div');
						div.style.cssText='padding:0 16px;';
						var a=document.createElement('a');
						var href=window.location.origin+'/index.html?page='+encodeURIComponent(e.page);
						if(e.arg)href+='&arg='+encodeURIComponent(e.arg);
						if(e.people)href+='&people='+encodeURIComponent(e.people);
						if(e.lang)href+='&lang='+encodeURIComponent(e.lang);
						if(e.cal)href+='&cal='+encodeURIComponent(e.cal);
						a.href=href;
						var label=e.title||e.page;
						if(!e.title){
							if(e.arg&&e.page!=='families'){label=e.arg.substring(0,24);if(e.arg.length>24)label+='\u2026'}
							else if(e.people){label=e.people.substring(0,24);if(e.people.length>24)label+='\u2026'}
						}
						a.textContent=label;
						a.style.cssText='display:block;text-decoration:none;color:#333;font:13px/1.4 sans-serif;cursor:pointer;overflow:hidden;text-overflow:ellipsis;';
						a.onmouseover=function(){this.style.background='#e8e8e8'};
						a.onmouseout=function(){this.style.background='transparent'};
						div.appendChild(a);
						favSub.appendChild(div);
					}
					var sepFav=document.createElement('div');
					sepFav.style.cssText='height:1px;background:#ddd;margin:4px 0;';
					favSub.appendChild(sepFav);
					var exFav=document.createElement('a');
					exFav.href='#';
					exFav.textContent=l.favExpandTitle||'Expand Favorites';
					exFav.style.cssText='display:block;padding:6px 16px;text-decoration:none;color:#333;font:13px/1.4 sans-serif;cursor:pointer;';
					exFav.onmouseover=function(){this.style.background='#e8e8e8'};
					exFav.onmouseout=function(){this.style.background='transparent'};
					exFav.onclick=function(e){e.preventDefault();e.stopPropagation();favSub.style.display='none';menuDrop.style.display='none';openTab(apiPageURL('/api/favorites/page'))};
					favSub.appendChild(exFav);
				}).catch(function(){});
			}
		};
		favItem.onmouseleave=function(){
			this.style.background='transparent';
			setTimeout(function(){if(!favSub.matches(':hover'))favSub.style.display='none'},100);
		};
		favSub.onmouseleave=function(){this.style.display='none'};
		var sep1=document.createElement('div');
		sep1.style.cssText='height:1px;background:#ddd;margin:4px 0;';
		menuDrop.appendChild(sep1);
		var devItem=document.createElement('div');
		devItem.id='__ht_dev_item';
		devItem.style.cssText='position:relative;display:block;padding:6px 16px;text-decoration:none;color:#333;font:14px/1.4 sans-serif;cursor:pointer;';
		devItem.textContent=l.devTitle+'\u25B6';
		_el.push(devItem);
		menuDrop.appendChild(devItem);
		var devSub=document.createElement('div');
		devSub.id='__ht_dev_sub';
		devSub.style.cssText='position:absolute;display:none;right:100%;left:auto;top:0;background:#fff;border:1px solid #999;border-radius:4px;box-shadow:0 2px 8px rgba(0,0,0,0.2);z-index:2147483647;min-width:120px;padding:4px 0;white-space:nowrap;';
		devItem.appendChild(devSub);
		var dbg=document.createElement('a');
		dbg.id='__ht_dbg_item';
		_el.push(dbg);
		dbg.href='#';
		dbg.textContent=l.debugTitle;
		dbg.style.cssText='display:block;padding:6px 16px;text-decoration:none;color:#333;font:13px/1.4 sans-serif;cursor:pointer;';
		dbg.onmouseover=function(){this.style.background='#e8e8e8'};
		dbg.onmouseout=function(){this.style.background='transparent'};
		dbg.onclick=function(e){e.preventDefault();e.stopPropagation();			devSub.style.display='none';menuDrop.style.display='none';toggleDevPanel()};
		devSub.appendChild(dbg);
		devItem.onmouseenter=function(){this.style.background='#e8e8e8';devSub.style.display='block'};
		devItem.onmouseleave=function(){this.style.background='transparent';setTimeout(function(){if(!devSub.matches(':hover'))devSub.style.display='none'},100)};
		devSub.onmouseleave=function(){this.style.display='none'};
		var sep2=document.createElement('div');
		sep2.style.cssText='height:1px;background:#ddd;margin:4px 0;';
		menuDrop.appendChild(sep2);
		var editItem=document.createElement('div');
		editItem.id='__ht_edit_item';
		editItem.style.cssText='position:relative;display:block;padding:6px 16px;text-decoration:none;color:#333;font:14px/1.4 sans-serif;cursor:pointer;';
		editItem.textContent=l.editTitle+'\u25B6';
		_el.push(editItem);
		menuDrop.appendChild(editItem);
		var editSub=document.createElement('div');
		editSub.id='__ht_edit_sub';
		editSub.style.cssText='position:absolute;display:none;right:100%;left:auto;top:0;background:#fff;border:1px solid #999;border-radius:4px;box-shadow:0 2px 8px rgba(0,0,0,0.2);z-index:2147483647;min-width:120px;padding:4px 0;white-space:nowrap;';
		editItem.appendChild(editSub);
		var copyUrl=document.createElement('a');
		copyUrl.id='__ht_copy_url_item';
		_el.push(copyUrl);
		copyUrl.href='#';
		copyUrl.textContent=l.copyUrlTitle;
		copyUrl.style.cssText='display:block;padding:6px 16px;text-decoration:none;color:#333;font:13px/1.4 sans-serif;cursor:pointer;';
		copyUrl.onmouseover=function(){this.style.background='#e8e8e8'};
		copyUrl.onmouseout=function(){this.style.background='transparent'};
		copyUrl.onclick=function(e){
			e.preventDefault();e.stopPropagation();
			editSub.style.display='none';menuDrop.style.display='none';
			try{navigator.clipboard.writeText(tabs[active]&&tabs[active].url?tabs[active].url:window.location.href)}catch(ex){}
		};
		editSub.appendChild(copyUrl);
		var editSep=document.createElement('div');
		editSep.style.cssText='height:1px;background:#ddd;margin:4px 0;';
		editSub.appendChild(editSep);
		var selectAll=document.createElement('a');
		selectAll.id='__ht_select_all_item';
		_el.push(selectAll);
		selectAll.href='#';
		selectAll.textContent=l.selectAllTitle;
		selectAll.style.cssText='display:block;padding:6px 16px;text-decoration:none;color:#333;font:13px/1.4 sans-serif;cursor:pointer;';
		selectAll.onmouseover=function(){this.style.background='#e8e8e8'};
		selectAll.onmouseout=function(){this.style.background='transparent'};
		selectAll.onclick=function(e){
			e.preventDefault();e.stopPropagation();
			editSub.style.display='none';menuDrop.style.display='none';
			var adoc=__ht_findGetActiveDoc(),awin=__ht_findGetActiveWin();
			var el=adoc.getElementById('main_page_data')||adoc.body;
			if(!el)return;
			var range=adoc.createRange();
			range.selectNodeContents(el);
			var sel=awin.getSelection();
			sel.removeAllRanges();
			sel.addRange(range);
		};
		editSub.appendChild(selectAll);
		var copyText=document.createElement('a');
		copyText.id='__ht_copy_text_item';
		_el.push(copyText);
		copyText.href='#';
		copyText.textContent=l.copyTextTitle;
		copyText.style.cssText='display:block;padding:6px 16px;text-decoration:none;color:#333;font:13px/1.4 sans-serif;cursor:pointer;';
		copyText.onmouseover=function(){this.style.background='#e8e8e8'};
		copyText.onmouseout=function(){this.style.background='transparent'};
		copyText.onclick=function(e){
			e.preventDefault();e.stopPropagation();
			editSub.style.display='none';menuDrop.style.display='none';
			try{var s=__ht_findGetActiveWin().getSelection().toString();if(s)navigator.clipboard.writeText(s)}catch(ex){}
		};
		editSub.appendChild(copyText);
		var setHomeSep=document.createElement('div');
		setHomeSep.style.cssText='height:1px;background:#ddd;margin:4px 0;';
		editSub.appendChild(setHomeSep);
		var setHome=document.createElement('a');
		setHome.id='__ht_set_home_item';
		_el.push(setHome);
		setHome.href='#';
		setHome.textContent=l.setHomeTitle;
		setHome.style.cssText='display:block;padding:6px 16px;text-decoration:none;color:#333;font:13px/1.4 sans-serif;cursor:pointer;';
		setHome.onmouseover=function(){this.style.background='#e8e8e8'};
		setHome.onmouseout=function(){this.style.background='transparent'};
		setHome.onclick=function(e){
			e.preventDefault();e.stopPropagation();
			editSub.style.display='none';menuDrop.style.display='none';
			var urlEl=document.getElementById('__ht_url');
			var cur=urlEl?urlEl.value:window.location.href;
			try{
				var u=new URL(cur,window.location.origin);
				var homePath=u.pathname+u.search;
				if(homePath.indexOf('/index.html')!==0&&homePath.indexOf('index.html')!==0)homePath='/index.html';
				fetch('/api/options',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded'},body:'home='+encodeURIComponent(homePath)}).then(function(r){
					if(r.ok){showBanner(l.homeSaved)}else{showBanner(l.err+' '+r.status)}
				}).catch(function(){showBanner(l.err)});
			}catch(ex){showBanner(l.err)}
		};
		editSub.appendChild(setHome);
		editItem.onmouseenter=function(){this.style.background='#e8e8e8';editSub.style.display='block'};
		editItem.onmouseleave=function(){this.style.background='transparent';setTimeout(function(){if(!editSub.matches(':hover'))editSub.style.display='none'},100)};
		editSub.onmouseleave=function(){this.style.display='none'};
		var optionsItem=document.createElement('a');
		optionsItem.id='__ht_options_item';
		optionsItem.href='#';
		optionsItem.style.cssText='display:block;padding:6px 16px;text-decoration:none;color:#333;font:14px/1.4 sans-serif;cursor:pointer;';
		optionsItem.textContent=l.optionsTitle;
		_el.push(optionsItem);
		menuDrop.appendChild(optionsItem);
		optionsItem.onclick=function(e){e.preventDefault();menuDrop.style.display='none';openTab(apiPageURL('/api/options/page'))};
		optionsItem.onmouseover=function(){this.style.background='#e8e8e8'};
		optionsItem.onmouseout=function(){this.style.background='transparent'};
		var sepHelp=document.createElement('div');
		sepHelp.style.cssText='height:1px;background:#ddd;margin:4px 0;';
		menuDrop.appendChild(sepHelp);
		var helpItem=document.createElement('a');
		helpItem.id='__ht_help_item';
		helpItem.href='#';
		helpItem.textContent=l.helpTitle;
		helpItem.style.cssText='display:block;padding:6px 16px;text-decoration:none;color:#333;font:14px/1.4 sans-serif;cursor:pointer;';
		helpItem.onclick=function(e){e.preventDefault();menuDrop.style.display='none';openTab(window.location.origin+'/index.html?page=documentation')};
		helpItem.onmouseover=function(){this.style.background='#e8e8e8'};
		helpItem.onmouseout=function(){this.style.background='transparent'};
		_el.push(helpItem);
		menuDrop.appendChild(helpItem);
		var sep3=document.createElement('div');
		sep3.style.cssText='height:1px;background:#ddd;margin:4px 0;';
		menuDrop.appendChild(sep3);
		var exitItem=document.createElement('a');
		exitItem.id='__ht_exit_item';
		exitItem.href='#';
		exitItem.textContent=l.exitTitle;
		exitItem.style.cssText='display:block;padding:6px 16px;text-decoration:none;color:#333;font:14px/1.4 sans-serif;cursor:pointer;';
		exitItem.onclick=function(e){e.preventDefault();menuDrop.style.display='none';closeWindow()};
		exitItem.onmouseover=function(){this.style.background='#e8e8e8'};
		exitItem.onmouseout=function(){this.style.background='transparent'};
		_el.push(exitItem);
		menuDrop.appendChild(exitItem);
		menuBtn.onclick=function(e){
			e.stopPropagation();
			var r=menuBtn.getBoundingClientRect();
			menuDrop.style.top=(r.bottom+2)+'px';
			menuDrop.style.display=(menuDrop.style.display=='none'||menuDrop.style.display=='')?'block':'none';
		};
		document.addEventListener('click',function(){menuDrop.style.display='none'});
		menuDrop.onclick=function(e){e.stopPropagation()};
		document.documentElement.insertBefore(b,document.documentElement.firstChild);
		var tb=document.createElement('div');
		tb.id='__ht_tabs';
		tb.style.cssText='position:fixed;top:'+ADDR_H+'px;left:0;right:0;height:'+TAB_H+'px;background:#d0d0d0;border-bottom:1px solid #999;z-index:2147483646;display:flex;align-items:stretch;padding:0;font:13px/1 sans-serif;overflow:hidden;';
		document.documentElement.appendChild(tb);
		var tabs={0:{type:'main',el:null,iframe:null,url:window.location.href}},cnt=1,active=0;
		tabs[0].history=[window.location.href];
		tabs[0].histIdx=0;
		tabs[0]._navLock=false;
		try{
			var _stored=sessionStorage.getItem('__ht_main_history');
			if(_stored){
				var _parsed=JSON.parse(_stored);
				if(_parsed&&_parsed.history&&_parsed.history.length){
					var _cur=window.location.href;
					var _found=-1;
					for(var _i=0;_i<_parsed.history.length;_i++){ if(_parsed.history[_i]===_cur){_found=_i;break;} }
					if(_found>=0){
						tabs[0].history=_parsed.history;
						tabs[0].histIdx=_found;
					} else {
						tabs[0].history=_parsed.history;
						tabs[0].histIdx=_parsed.history.length-1;
						// If current URL differs from last, push it
						if(_parsed.history[_parsed.history.length-1]!==_cur){
							if(tabs[0].histIdx < tabs[0].history.length-1) tabs[0].history=tabs[0].history.slice(0,tabs[0].histIdx+1);
							tabs[0].history.push(_cur);
							tabs[0].histIdx=tabs[0].history.length-1;
							if(tabs[0].history.length>10){tabs[0].history.shift();tabs[0].histIdx--;}
						}
						tabs[0].url=_cur;
					}
				}
			}
		}catch(e){}
		function pushTabHistory(idx,url){
			var rec=tabs[idx];
			if(!rec) return;
			if(rec._navLock){rec._navLock=false;updateNavButtons();if(idx===0){try{sessionStorage.setItem('__ht_main_history',JSON.stringify({history:rec.history,histIdx:rec.histIdx}));}catch(e){}}return;}
			if(!rec.history){rec.history=[rec.url||url];rec.histIdx=0;}
			if(rec.history[rec.histIdx]===url){rec.url=url;updateNavButtons();return;}
			for(var _k=0;_k<rec.history.length;_k++){ if(rec.history[_k]===url){ rec.histIdx=_k; rec.url=url; if(idx===0) try{sessionStorage.setItem('__ht_main_history',JSON.stringify({history:rec.history,histIdx:rec.histIdx}));}catch(e){} updateNavButtons(); return; } }
			if(rec.histIdx < rec.history.length-1) rec.history=rec.history.slice(0,rec.histIdx+1);
			rec.history.push(url);
			rec.histIdx=rec.history.length-1;
			if(rec.history.length>10){rec.history.shift();rec.histIdx--;}
			rec.url=url;
			if(idx===0){try{sessionStorage.setItem('__ht_main_history',JSON.stringify({history:rec.history,histIdx:rec.histIdx}));}catch(e){}}
			if(idx===active) updateNavButtons();
		}
		function updateNavButtons(){
			var rec=tabs[active];
			var pb=document.getElementById('__ht_prev');
			var nb=document.getElementById('__ht_next');
			if(!pb||!nb) return;
			var canPrev=rec&&rec.history&&rec.histIdx>0;
			var canNext=rec&&rec.history&&rec.histIdx<rec.history.length-1;
			pb.disabled=!canPrev;
			nb.disabled=!canNext;
			pb.style.opacity=canPrev?'1':'0.4';
			nb.style.opacity=canNext?'1':'0.4';
			pb.style.cursor=canPrev?'pointer':'default';
			nb.style.cursor=canNext?'pointer':'default';
		}
		function goPrev(){
			var rec=tabs[active];
			if(!rec||!rec.history||rec.histIdx<=0) return;
			rec.histIdx--;
			rec._navLock=true;
			var target=rec.history[rec.histIdx];
			rec.url=target;
			if(active==0){try{sessionStorage.setItem('__ht_main_history',JSON.stringify({history:rec.history,histIdx:rec.histIdx}));}catch(e){} window.location.href=target; } else { rec._pendingScroll=true; rec._pendingSx=0; rec._pendingSy=0; try{rec.iframe.src=target;}catch(e){try{rec.iframe.src=target;}catch(ex){}} }
			var ue=document.getElementById('__ht_url'); if(ue) ue.value=target;
			checkFavStar(target);
			updateNavButtons();
		}
		function goNext(){
			var rec=tabs[active];
			if(!rec||!rec.history||rec.histIdx>=rec.history.length-1) return;
			rec.histIdx++;
			rec._navLock=true;
			var target=rec.history[rec.histIdx];
			rec.url=target;
			if(active==0){try{sessionStorage.setItem('__ht_main_history',JSON.stringify({history:rec.history,histIdx:rec.histIdx}));}catch(e){} window.location.href=target; } else { rec._pendingScroll=true; rec._pendingSx=0; rec._pendingSy=0; try{rec.iframe.src=target;}catch(e){try{rec.iframe.src=target;}catch(ex){}} }
			var ue=document.getElementById('__ht_url'); if(ue) ue.value=target;
			checkFavStar(target);
			updateNavButtons();
		}
		function mkTab(idx){
			var t=document.createElement('div');
			t.className='__ht_t';t.dataset.idx=idx;
			t.style.cssText='padding:2px 6px;cursor:pointer;border-right:1px solid #999;display:flex;align-items:center;white-space:nowrap;';
			return t;
		}
		function htTabScrollWin(idx){
			try{
				if(idx==0) return window;
				var rec=tabs[idx];
				if(rec&&rec.iframe&&rec.iframe.contentWindow) return rec.iframe.contentWindow;
			}catch(e){}
			return null;
		}
		function htTabSaveScroll(idx){
			try{
				if(idx===undefined||idx===null) return;
				var rec=tabs[idx];
				if(idx!==0&&!rec) return;
				var w=htTabScrollWin(idx);
				if(!w) return;
				var x=w.scrollX||w.pageXOffset||0, y=w.scrollY||w.pageYOffset||0;
				if(idx===0){tabs[0].sx=x;tabs[0].sy=y;}else{rec.sx=x;rec.sy=y;}
			}catch(e){}
		}
		function htTabRestoreScroll(idx){
			try{
				var rec=tabs[idx];
				if(!rec) return;
				var x,y;
				if(rec._pendingScroll){ x=rec._pendingSx||0; y=rec._pendingSy||0; }
				else { x=rec.sx||0; y=rec.sy||0; }
				var w=htTabScrollWin(idx);
				if(!w) return;
				w.scrollTo(x,y);
			}catch(e){}
		}
		function selTab(idx){
			if(idx!==active) htTabSaveScroll(active);
			for(var k in tabs){
				if(tabs[k].el){
					tabs[k].el.style.background=(k==idx?'#f5f5f5':'#d0d0d0');
					tabs[k].el.style.fontWeight=(k==idx?'bold':'normal');
				}
				if(tabs[k].iframe)tabs[k].iframe.style.display=(k==idx?'':'none');
			}
			document.body.style.display=(idx==0?'':'none');
			active=idx;
			htTabRestoreScroll(idx);
			var e=document.getElementById('__ht_url');
			if(e&&tabs[idx])e.value=tabs[idx].url||window.location.href;
			checkFavStar(tabs[idx]?tabs[idx].url:window.location.href);
			updateNavButtons();
		}
		function closeTab(idx){
			if(idx==0||!tabs[idx])return;
			try{
				var rec=tabs[idx];
				if(rec._viewerFixInterval) clearInterval(rec._viewerFixInterval);
				if(rec._viewerFixTimeout) clearTimeout(rec._viewerFixTimeout);
			}catch(e){}
			if(tabs[idx].iframe)tabs[idx].iframe.remove();
			if(tabs[idx].el)tabs[idx].el.remove();
			delete tabs[idx];
			if(active==idx)selTab(0);
		}
		function openTab(url){
			var idx=cnt++;
			var t=mkTab(idx);
			t.style.background='#d0d0d0';
			var sp=document.createElement('span');
			try{sp.textContent=new URL(url).pathname.split('/').pop()||l.tab}catch(e){sp.textContent=l.tab}
			t.appendChild(sp);
			var x=document.createElement('span');
			x.textContent='×';x.style.cssText='margin-left:5px;cursor:pointer;font-weight:bold;color:#666;';
			x.onclick=function(e){e.stopPropagation();closeTab(idx)};
			t.appendChild(x);
			t.onclick=function(){selTab(idx)};
			tb.appendChild(t);
			var f=document.createElement('iframe');
			f.src=url;
			f.style.cssText='position:fixed;top:'+BAR_H+'px;left:0;right:0;bottom:0;width:100%;height:calc(100vh - '+BAR_H+'px);border:none;z-index:1000;';
			f.style.display='none';
			document.documentElement.appendChild(f);
			tabs[idx]={type:'iframe',el:t,iframe:f,url:url,history:[url],histIdx:0,_navLock:false};
			// Early viewer fix for new window: poll to set htLocalImgSrc and inject style before page JS runs (fixes images not visible).
			var _viewerFixInterval=setInterval(function(){
				try{
					var _iw=f.contentWindow;
					if(_iw){_iw.htLocalImgSrc=true;_iw.__ht_localImgSrc=true;}
					var _idoc=f.contentDocument;
					if(_idoc && _idoc.documentElement && !_idoc.getElementById('__ht_viewer_fix')){
						var _s=_idoc.createElement('style');
						_s.id='__ht_viewer_fix';
						_s.textContent=__htViewerFixCSS(BAR_H);
						_idoc.documentElement.appendChild(_s);
					}
				}catch(e){}
			},10);
			tabs[idx]._viewerFixInterval=_viewerFixInterval;
			var _viewerFixTimeout=setTimeout(function(){try{clearInterval(_viewerFixInterval);}catch(e){}}, 10000);
			tabs[idx]._viewerFixTimeout=_viewerFixTimeout;
			f.addEventListener('load',function(){
				try{clearInterval(_viewerFixInterval);}catch(e){}
				try{clearTimeout(_viewerFixTimeout);}catch(e){}
				// Clear pending navigation scroll ownership; the loaded document now owns its scroll position.
				try{
					var _tr=tabs[idx];
					if(_tr&&_tr._pendingScroll){_tr.sx=_tr._pendingSx||0;_tr.sy=_tr._pendingSy||0;_tr._pendingScroll=false;_tr._pendingSx=0;_tr._pendingSy=0;}
				}catch(e){}
				try{
					var idoc=f.contentDocument||f.contentWindow.document;
					if(!idoc)return;
					var iw=f.contentWindow;
					// Fix broken format/images in new window (iframe): inject viewer style and local image flag.
					try{iw.htLocalImgSrc=true;iw.__ht_localImgSrc=true;}catch(e){}
					try{
						var _style=idoc.createElement('style');
						if(!idoc.getElementById('__ht_viewer_fix')){
							_style.id='__ht_viewer_fix';
							_style.textContent=''; // tab iframes sit below viewer chrome: no offsets needed
							if(idoc.documentElement) idoc.documentElement.appendChild(_style);
						}
					}catch(e){}
					// Fix images not visible in new window: convert external https:// URLs to local (preserve root-relative)
					try{
						var imgs=idoc.querySelectorAll('img');
						for(var _i=0;_i<imgs.length;_i++){
							var _img=imgs[_i];
							var _src=_img.getAttribute('src')||'';
							if(_src.indexOf('https://www.historytracers.org/')===0){
								var _local=_src.replace('https://www.historytracers.org/', window.location.origin+'/');
								_img.setAttribute('src', _local);
								// Only reset visibility for viewer-hidden images (those we just fixed)
								try{
									if(_img.style.visibility==='hidden') _img.style.visibility='';
									if(_img.style.display==='none' && !_img.hasAttribute('hidden')) _img.style.display='';
								}catch(e){}
							}
						}
					}catch(e){}
					tabs[idx].url=iw.location.href;
					pushTabHistory(idx, iw.location.href);
					_favGen++;
					recordHistory(iw.location.href, idoc.title);
					if(active==idx){
						var urlEl=document.getElementById('__ht_url');
						if(urlEl)urlEl.value=iw.location.href;
						checkFavStar(tabs[idx].url);
					}
					var titleEl=idoc.querySelector('title');
					if(!titleEl){sp.textContent=new URL(iw.location.href).pathname.split('/').pop()||l.tab;return}
					var update=function(){sp.textContent=idoc.title||new URL(iw.location.href).pathname.split('/').pop()||l.tab};
					update();
					var mo=new MutationObserver(update);
					mo.observe(titleEl,{childList:true,subtree:true,characterData:true});
					idoc.addEventListener('click',function(ie){
						// A link whose own handler already cancelled the click
						// (e.g. tree links: onclick="htLoadPage(...); return false;")
						// navigates in place, as in Firefox/Chromium; opening it in a
						// new tab too would duplicate the navigation.
						if(ie.defaultPrevented)return;
						var ia=ie.target.closest('a');
						if(ia&&ia.target==='_blank'){ie.preventDefault();openOrExternal(ia.href)}
					});
					var _irs=iw.history.replaceState;
					iw.history.replaceState=function(){
						var oldUrl=iw.location.href;
						_irs.apply(this,arguments);
						try{
							var nu=new URL(arguments[2],oldUrl);
							tabs[idx].url=nu.href;
							pushTabHistory(idx, nu.href);
							_favGen++;
							recordHistory(nu.href, idoc.title);
							if(active==idx){var urlEl=document.getElementById('__ht_url');if(urlEl)urlEl.value=nu.href;checkFavStar(nu.href)}
						}catch(e){}
					};
					var _ips=iw.history.pushState;
					iw.history.pushState=function(){
						var oldUrl=iw.location.href;
						_ips.apply(this,arguments);
						try{
							var nu=new URL(arguments[2],oldUrl);
							tabs[idx].url=nu.href;
							pushTabHistory(idx, nu.href);
							_favGen++;
							recordHistory(nu.href, idoc.title);
							if(active==idx){var urlEl=document.getElementById('__ht_url');if(urlEl)urlEl.value=nu.href;checkFavStar(nu.href)}
						}catch(e){}
					};
					iw.addEventListener('popstate',function(){
						tabs[idx].url=iw.location.href;
						pushTabHistory(idx, iw.location.href);
						_favGen++;
						if(active==idx){var urlEl=document.getElementById('__ht_url');if(urlEl)urlEl.value=iw.location.href;checkFavStar(iw.location.href)}
					});
				}catch(e){}
			});
			selTab(idx);
			return{closed:false,close:function(){closeTab(idx)}};
		}
		var t0=mkTab(0);
		t0.style.background='#f5f5f5';t0.style.fontWeight='bold';
		t0.textContent=l.main;
		t0.onclick=function(){selTab(0)};
		tb.appendChild(t0);
		tabs[0].el=t0;
		setTimeout(updateNavButtons,100);
		(function(){
			var titleEl=document.querySelector('title');
			if(!titleEl)return;
			var mo=new MutationObserver(function(){t0.textContent=document.title||l.main});
			mo.observe(titleEl,{childList:true,subtree:true,characterData:true});
		})();
		document.body.style.marginTop=BAR_H+'px'; // match viewer chrome exactly so content aligns with other browsers
		function openOrExternal(url){
			try{
				var u=new URL(url,window.location.origin);
				if(u.origin!==window.location.origin){
					_htOpenExternal(url);
					return;
				}
				var p=u.pathname;
				if(p.indexOf('/print/view')===0){
					openTab(url);
					return;
				}
				// "/" is the application too: the file server redirects
				// /index.html?... there, so pages live at /?page=...
				if(p!=='/'&&p.indexOf('/index.html')!==0&&p.indexOf('index.html')!==0&&p.indexOf('/csv/')!==0&&p.indexOf('/gedcom/')!==0&&p.indexOf('/print/')!==0){
					_htOpenExternal(url);
					return;
				}
			}catch(e){}
			openTab(url);
		}
		function _htOpenExternal(url){
			try{
				var h={};
				try{var t=window.__ht_token||sessionStorage.__ht_token||'';if(t)h['X-HT-Token']=t}catch(e){}
				fetch('/api/open/external?url='+encodeURIComponent(url),{headers:h});
			}catch(e){}
		}
		function showBanner(msg){
			var b=document.createElement('div');
			b.style.cssText='position:fixed;top:'+(BAR_H+5)+'px;left:50%;transform:translateX(-50%);background:#333;color:#fff;padding:8px 20px;border-radius:4px;font:13px/1.4 sans-serif;z-index:2147483647;box-shadow:0 2px 8px rgba(0,0,0,0.3);pointer-events:none;transition:opacity .3s;';
			b.textContent=msg;
			document.documentElement.appendChild(b);
			setTimeout(function(){b.style.opacity='0';setTimeout(function(){b.remove()},300)},2500);
		}
		// Error banner with a read-only retry: it only re-reads the favorite
		// state, so a failure after the toggle POST cannot duplicate the toggle.
		function showFavRetry(msg,url){
			var old=document.getElementById('__ht_fav_retry');
			if(old)old.remove();
			var b=document.createElement('div');
			b.id='__ht_fav_retry';
			b.style.cssText='position:fixed;top:'+(BAR_H+5)+'px;left:50%;transform:translateX(-50%);background:#333;color:#fff;padding:8px 12px;border-radius:4px;font:13px/1.4 sans-serif;z-index:2147483647;box-shadow:0 2px 8px rgba(0,0,0,0.3);display:flex;align-items:center;gap:8px;';
			var span=document.createElement('span');
			span.textContent=msg;
			b.appendChild(span);
			var retry=document.createElement('button');
			retry.textContent=l.retryLabel||'Retry';
			retry.style.cssText='padding:2px 10px;cursor:pointer;border:1px solid #999;background:#e8e8e8;color:#333;border-radius:3px;font:12px/1.4 sans-serif;';
			retry.onclick=function(){
				retry.disabled=true;
				checkFavStar(url,true).then(function(){b.remove()}).catch(function(err){
					retry.disabled=false;
					span.textContent=l.err+': '+(err&&err.message||'');
				});
			};
			b.appendChild(retry);
			document.documentElement.appendChild(b);
		}
		window.open=function(url,name,features){
			var isPrintWindow = (!url||url==='about:blank'||url===''||name==='PRINT');
			if(isPrintWindow){
				// Create a visible print preview instead of hidden 1x1 iframe.
				// Previous hidden iframe (left:-9999px, 1x1) prevented window.print() from showing dialog in some webviews.
				var oldF=document.getElementById('__ht_print_frame');
				if(oldF) oldF.remove();
				var oldBg=document.getElementById('__ht_print_bg');
				if(oldBg) oldBg.remove();
				var bg=document.createElement('div');
				bg.id='__ht_print_bg';
				bg.style.cssText='position:fixed;top:0;left:0;right:0;height:'+BAR_H+'px;background:#f5f5f5;border-bottom:1px solid #999;z-index:2147483647;display:flex;align-items:center;padding:0 8px;font:13px sans-serif;';
				var msg=document.createElement('span');
				msg.textContent=l.printPreview;
				msg.style.cssText='flex:1;color:#333;font-weight:bold;';
				var _closed=false; var _printed=false;
				var closeBtn=document.createElement('button');
				closeBtn.textContent='\u00D7 '+l.closeLabel;
				closeBtn.style.cssText='padding:4px 12px;cursor:pointer;border:1px solid #999;background:#e8e8e8;border-radius:3px;';
				closeBtn.onclick=function(){ _closed=true; try{document.getElementById('__ht_print_frame').remove()}catch(e){}; try{bg.remove()}catch(e){}; };
				var printBtn=document.createElement('button');
				printBtn.textContent=l.printLabel;
				printBtn.style.cssText='padding:4px 12px;cursor:pointer;border:1px solid #555;background:#555;color:#fff;border-radius:3px;margin-right:6px;';
				printBtn.onclick=function(){
					if(_closed || _printed) return;
					_printed=true;
					try{
						var fr=document.getElementById('__ht_print_frame');
						if(fr&&fr.contentWindow){ fr.contentWindow.focus(); fr.contentWindow.print(); }
						else window.print();
					}catch(e){
						try{window.print()}catch(e2){}
					}
				};
				var extBtn=document.createElement('button');
				extBtn.textContent=l.openBrowser;
				extBtn.title=l.openBrowserTitle;
				extBtn.style.cssText='padding:4px 10px;cursor:pointer;border:1px solid #999;background:#fff;color:#333;border-radius:3px;margin-right:6px;';
				extBtn.onclick=function(){
					try{
						var htmlVal='';
						try{ var fr2=document.getElementById('__ht_print_frame'); if(fr2&&fr2.contentDocument) htmlVal=fr2.contentDocument.documentElement.outerHTML; }catch(e){}
						if(!htmlVal) htmlVal=_html;
						if(!htmlVal) return;
						var tk='';
						try{tk=window.__ht_token||sessionStorage.__ht_token||''}catch(e){}
						var hdr={'Content-Type':'text/html'};
						if(tk) hdr['X-HT-Token']=tk;
						fetch('/api/print/store',{method:'POST',headers:hdr,body:htmlVal}).then(function(r){return r.text()}).then(function(p){
							var oh={};if(tk)oh['X-HT-Token']=tk;fetch('/api/open/external?url='+encodeURIComponent(window.location.origin+p),{headers:oh});
						}).catch(function(e){ try{showBanner(l.err+': '+(e&&e.message||''));}catch(ex){} });
					}catch(e){}
				};
				// Save the printable preview as a PDF file. The viewer renders the
				// document off-screen and writes it directly to the chosen path;
				// when the platform cannot do that, fall back to the print dialog
				// (which offers a PDF destination).
				function fallbackPdfPrint(){
					try{
						var fr3=document.getElementById('__ht_print_frame');
						if(fr3&&fr3.contentWindow){ fr3.contentWindow.focus(); fr3.contentWindow.print(); }
						else window.print();
					}catch(e){ try{window.print();}catch(e2){} }
				}
				var _savingPdf=false;
				var pdfBtn=document.createElement('button');
				pdfBtn.textContent=l.savePdf;
				pdfBtn.title=l.savePdfTitle;
				pdfBtn.style.cssText='padding:4px 10px;cursor:pointer;border:1px solid #999;background:#fff;color:#333;border-radius:3px;margin-right:6px;';
				pdfBtn.onclick=function(){
					if(_closed || _savingPdf) return;
					var htmlVal='';
					var title='';
					try{
						var fr4=document.getElementById('__ht_print_frame');
						if(fr4&&fr4.contentDocument){
							htmlVal=fr4.contentDocument.documentElement.outerHTML;
							title=fr4.contentDocument.title;
						}
					}catch(e){}
					if(!htmlVal) htmlVal=_html;
					if(!title) title=document.title;
					if(!htmlVal || typeof htSavePdf!=='function'){ fallbackPdfPrint(); return; }
					_savingPdf=true;
					var originalText=pdfBtn.textContent;
					pdfBtn.disabled=true;
					pdfBtn.textContent=l.saving;
					var done=function(msg){
						_savingPdf=false;
						pdfBtn.disabled=false;
						pdfBtn.textContent=originalText;
						if(msg) showBanner(msg);
					};
					var isActivePreview=function(){
						return !_closed && document.getElementById('__ht_print_bg')===bg;
					};
					var fallback=function(){
						if(isActivePreview()) fallbackPdfPrint();
					};
					var base=window.location.origin;
					if(!base||base==='null') base=document.baseURI;
					try{
						htSavePdf(htmlVal, title, base).then(function(res){
							res=String(res||'');
							if(res.indexOf('ok:')===0) done(l.pdfSaved+res.substring(3));
							else if(res.indexOf('error:')===0) done(res.substring(6));
							else if(res==='unsupported'){ done(''); fallback(); }
							else done('');
						}).catch(function(err){
							done('');
							fallback();
						});
					}catch(e){ done(''); fallbackPdfPrint(); }
				};
				bg.appendChild(msg);
				bg.appendChild(extBtn);
				bg.appendChild(pdfBtn);
				bg.appendChild(printBtn);
				bg.appendChild(closeBtn);
				document.documentElement.appendChild(bg);
				var f=document.createElement('iframe');
				f.id='__ht_print_frame';
				f.style.cssText='position:fixed;top:'+BAR_H+'px;left:0;right:0;bottom:0;width:100%;height:calc(100vh - '+BAR_H+'px);border:none;z-index:2147483646;background:#fff;';
				document.documentElement.appendChild(f);
				f.addEventListener('load', function(){ try{__htAttachAltF4(f.contentDocument||f.contentWindow.document);}catch(e){} });
				var iw=f.contentWindow;
				var _html='';
				var _onload=null;
				// Ensure we have a usable document; contentWindow may be null until appended, poll if needed
				if(!iw){
					// Fallback: use data URL navigation (will trigger openOrExternal path)
					return {document:{write:function(){},close:function(){}},focus:function(){},close:function(){},print:function(){},set onload(cb){},get onload(){return null},closed:false};
				}
				var idoc=iw.document;
				return {
					get document(){
						var self=this;
						return {
							write: function(s){ _html+=s; },
							close: function(){
								try{
									idoc.open();
									idoc.write(_html);
									idoc.close();
									// Ensure the printed page self-prints even if opener fails
									setTimeout(function(){
										if(_closed || _printed) return;
										_printed=true;
										try{
											if(idoc.body && !idoc.querySelector('script[data-ht-print]')){
												// If the document already contains its own print script, don't duplicate
												var hasPrintScript = _html.indexOf('window.print')>=0;
												if(!hasPrintScript){
													var sc=idoc.createElement('script');
													sc.setAttribute('data-ht-print','1');
													sc.textContent='setTimeout(function(){if(window.__ht_printGuard) return; window.__ht_printGuard=true; try{window.print();}catch(e){}},350);';
													idoc.body.appendChild(sc);
												}
											}
										}catch(e){}
									},120);
								}catch(e){}
							},
							get documentElement(){ try{return idoc.documentElement}catch(e){return null} }
						};
					},
					focus: function(){try{iw.focus()}catch(e){} try{f.focus()}catch(e){}},
					close: function(){ if(_closed) return; _closed=true; try{f.remove()}catch(e){}; try{bg.remove()}catch(e){}; },
					print: function(){
						if(_closed || _printed) return;
						_printed=true;
						setTimeout(function(){
							if(_closed) return;
							try{iw.focus();}catch(e){}
							try{ if(!_closed) iw.print(); }catch(e){ if(!_closed) try{ window.print(); }catch(e2){} }
						},360);
					},
					setTimeout: function(fn,ms){return setTimeout(fn,ms)},
					get onload(){return _onload},
					set onload(cb){
						_onload=cb;
						if(typeof cb==='function'){
							var self=this;
							setTimeout(function(){
								if(_closed) return;
								try{cb.call(self)}catch(e){}
								// Ensure print is triggered even if caller forgets or print was blocked
								setTimeout(function(){ if(_closed || _printed) return; try{self.print()}catch(e){}},650);
							},180);
						}
					},
					get closed(){ return _closed; }
				};
			}
			openOrExternal(url);
			return {closed:true};
		};
		function toggleDevPanel(){
			var dp=document.getElementById('__ht_dev_panel');
			if(dp){dp.style.display=dp.style.display==='none'?'':'none';return}
			dp=document.createElement('div');
			dp.id='__ht_dev_panel';
			dp.style.cssText='position:fixed;top:'+BAR_H+'px;right:0;width:45%;bottom:0;background:#1e1e1e;border-left:2px solid #444;z-index:999999;display:flex;flex-direction:column;';
			var hdr=document.createElement('div');
			hdr.style.cssText='display:flex;justify-content:space-between;align-items:center;padding:4px 8px;background:#2d2d2d;color:#ccc;font:13px/1.4 sans-serif;border-bottom:1px solid #444;';
			hdr.textContent='DevTools';
			var cls=document.createElement('span');
			cls.textContent='\u00D7';
			cls.style.cssText='cursor:pointer;font:bold 18px/1 monospace;color:#999;padding:0 4px;';
			cls.onclick=function(){dp.style.display='none'};
			hdr.appendChild(cls);
			dp.appendChild(hdr);
			var fi=document.createElement('iframe');
			fi.src=window.location.origin+'/api/dev/page?lang='+encodeURIComponent(getLang())+'&cal='+encodeURIComponent(getCal());
			fi.style.cssText='flex:1;border:none;width:100%;';
			fi.addEventListener('load', function(){ try{__htAttachAltF4(fi.contentDocument||fi.contentWindow.document);}catch(e){} });
			dp.appendChild(fi);
			document.documentElement.appendChild(dp);
		}
		document.addEventListener('click',function(e){
			// Respect links handled in place by the page (see the iframe listener).
			if(e.defaultPrevented)return;
			var a=e.target.closest('a');
			if(a&&a.target==='_blank'){e.preventDefault();openOrExternal(a.href)}
		});
		(function(){
			function trackNav(urlParam){
				try{
					var u=new URL(urlParam,window.location.origin);
					tabs[0].url=u.href;
					pushTabHistory(0, u.href);
					var urlEl=document.getElementById('__ht_url');
					if(urlEl)urlEl.value=u.href;
					recordHistory(urlParam);
				}catch(e){}
			}
			var _rs=window.history.replaceState;
			window.history.replaceState=function(){
				_rs.apply(this,arguments);
				_favGen++;
				trackNav(arguments[2]);
				setTimeout(checkFavStar,200);
			};
			var _ps=window.history.pushState;
			window.history.pushState=function(){
				_ps.apply(this,arguments);
				_favGen++;
				trackNav(arguments[2]);
				setTimeout(checkFavStar,200);
			};
			window.addEventListener('popstate',function(){_favGen++;tabs[0].url=window.location.href;pushTabHistory(0, window.location.href);var urlEl=document.getElementById('__ht_url');if(urlEl)urlEl.value=window.location.href;setTimeout(checkFavStar,200)});
		})();
		// --- Viewer Find (Ctrl+F) like editor ---
		var __ht_findMatches=[];
		var __ht_findIndex=-1;
		function __ht_findGetActiveDoc(){
			try{
				if(typeof active!=='undefined' && active!==0 && tabs[active] && tabs[active].iframe){
					var f=tabs[active].iframe;
					var d=f.contentDocument||f.contentWindow.document;
					if(d) return d;
				}
			}catch(e){}
			return document;
		}
		function __ht_findGetActiveWin(){
			try{
				if(typeof active!=='undefined' && active!==0 && tabs[active] && tabs[active].iframe){
					var f=tabs[active].iframe;
					var w=f.contentWindow;
					if(w) return w;
				}
			}catch(e){}
			return window;
		}
		function __ht_findClear(doc){
			var docs=[];
			if(doc){
				docs.push(doc);
				try{
					for(var i=0;i<__ht_findMatches.length;i++){
						try{
							var od=__ht_findMatches[i] && __ht_findMatches[i].ownerDocument;
							if(od && od!==doc){
								var already=false;
								for(var k=0;k<docs.length;k++) if(docs[k]===od){already=true;break;}
								if(!already) docs.push(od);
							}
						}catch(e){}
					}
				}catch(e){}
			} else {
				try{
					var seen=[];
					for(var i=0;i<__ht_findMatches.length;i++){
						try{
							var od=__ht_findMatches[i] && __ht_findMatches[i].ownerDocument;
							if(od){
								var already=false;
								for(var k=0;k<seen.length;k++) if(seen[k]===od){already=true;break;}
								if(!already){seen.push(od); docs.push(od);}
							}
						}catch(e){}
					}
				}catch(e){}
				try{
					var ad=__ht_findGetActiveDoc();
					if(ad){
						var already=false;
						for(var k=0;k<docs.length;k++) if(docs[k]===ad){already=true;break;}
						if(!already) docs.push(ad);
					}
				}catch(e){}
				if(docs.length===0){
					try{ docs.push(document); }catch(e){}
				}
			}
			for(var di=0;di<docs.length;di++){
				var d=docs[di];
				if(!d) continue;
				try{
					var marks=d.querySelectorAll('mark.__ht_find_mark');
					for(var i=0;i<marks.length;i++){
						var m=marks[i];
						var p=m.parentNode;
						if(!p) continue;
						var txt=d.createTextNode(m.textContent);
						p.replaceChild(txt, m);
						p.normalize();
					}
				}catch(e){}
			}
		}
		function __ht_findUpdateCount(text){
			var el=document.getElementById('__ht_findCount');
			if(el) el.textContent=text;
		}
		function __ht_findSelect(idx, keepFocus){
			var doc=__ht_findGetActiveDoc();
			try{
				var prev=doc.querySelector('mark.__ht_find_mark_current');
				if(prev) prev.classList.remove('__ht_find_mark_current');
			}catch(e){}
			if(idx<0||idx>=__ht_findMatches.length) return;
			var el=__ht_findMatches[idx];
			try{
				el.classList.add('__ht_find_mark_current');
				el.scrollIntoView({block:'center',behavior:'smooth'});
			}catch(e){try{el.scrollIntoView();}catch(ex){}}
			__ht_findUpdateCount((idx+1)+l.findOf+__ht_findMatches.length);
			if(!keepFocus){
				try{document.getElementById('__ht_findInput').focus();}catch(e){}
			}
		}
		function __ht_findDoSearch(){
			var doc=__ht_findGetActiveDoc();
			var input=document.getElementById('__ht_findInput');
			var query=input?input.value:'';
			__ht_findClear();
			__ht_findMatches=[];
			__ht_findIndex=-1;
			if(!query){
				__ht_findUpdateCount('');
				return;
			}
			var walker;
			try{
				walker=doc.createTreeWalker(doc.body, NodeFilter.SHOW_TEXT, {
					acceptNode: function(node){
						try{
							if(!node.parentElement) return NodeFilter.FILTER_REJECT;
							var p=node.parentElement;
							var tag=p.tagName;
							if(tag==='SCRIPT'||tag==='STYLE'||tag==='NOSCRIPT') return NodeFilter.FILTER_REJECT;
							if(p.closest){
								if(p.closest('#__ht_addr,#__ht_tabs,#__ht_findBar,#__ht_find_style,#__ht_style')) return NodeFilter.FILTER_REJECT;
								if(p.closest('mark.__ht_find_mark')) return NodeFilter.FILTER_REJECT;
							}
							try{
								var anc=p;
								while(anc && anc!==doc.body && anc!==doc.documentElement){
									if(anc.hasAttribute && anc.hasAttribute('hidden')) return NodeFilter.FILTER_REJECT;
									var cs=null;
									try{ cs=(anc.ownerDocument.defaultView||window).getComputedStyle(anc); }catch(e){}
									if(cs){
										if(cs.display==='none' || cs.visibility==='hidden') return NodeFilter.FILTER_REJECT;
									}
									anc=anc.parentElement;
								}
								try{
									var pcs=null;
									try{ pcs=(p.ownerDocument.defaultView||window).getComputedStyle(p); }catch(e){}
									if(pcs && (pcs.display==='none' || pcs.visibility==='hidden')) return NodeFilter.FILTER_REJECT;
									if(p.getClientRects && p.getClientRects().length===0) return NodeFilter.FILTER_REJECT;
									if(p.offsetParent===null && pcs && pcs.position!=='fixed'){
										try{
											var rect=p.getBoundingClientRect();
											if(rect.width===0 && rect.height===0) return NodeFilter.FILTER_REJECT;
										}catch(e){}
									}
								}catch(e){}
							}catch(e){}
							var v=node.nodeValue;
							if(!v || !v.trim()) return NodeFilter.FILTER_REJECT;
							return NodeFilter.FILTER_ACCEPT;
						}catch(e){return NodeFilter.FILTER_REJECT;}
					}
				});
			}catch(e){__ht_findUpdateCount('0'+l.findMatches);return;}
			var nodes=[];
			var n;
			while(n=walker.nextNode()) nodes.push(n);
			for(var i=0;i<nodes.length;i++){
				var node=nodes[i];
				var text=node.nodeValue;
				var frag=null;
				var lastIdx=0;
				var idx=0;
				while(true){
					var pos=text.indexOf(query, idx);
					if(pos===-1) break;
					if(!frag) frag=doc.createDocumentFragment();
					if(pos>lastIdx) frag.appendChild(doc.createTextNode(text.substring(lastIdx, pos)));
					var mark=doc.createElement('mark');
					mark.className='__ht_find_mark';
					mark.textContent=text.substring(pos, pos+query.length);
					frag.appendChild(mark);
					__ht_findMatches.push(mark);
					lastIdx=pos+query.length;
					idx=pos+query.length;
					if(idx>=text.length) break;
				}
				if(frag){
					if(lastIdx < text.length) frag.appendChild(doc.createTextNode(text.substring(lastIdx)));
					try{node.parentNode.replaceChild(frag, node);}catch(e){}
				}
			}
			if(__ht_findMatches.length>0){
				__ht_findUpdateCount(__ht_findMatches.length+l.findMatches);
			}else{
				__ht_findUpdateCount('0'+l.findMatches);
			}
		}
		function __ht_findNext(keepFocus){
			if(__ht_findMatches.length===0) return;
			__ht_findIndex=(__ht_findIndex+1)%__ht_findMatches.length;
			__ht_findSelect(__ht_findIndex, keepFocus);
		}
		function __ht_findPrev(){
			if(__ht_findMatches.length===0) return;
			__ht_findIndex=(__ht_findIndex-1+__ht_findMatches.length)%__ht_findMatches.length;
			__ht_findSelect(__ht_findIndex, false);
		}
		function __ht_findOpen(){
			var bar=document.getElementById('__ht_findBar');
			if(!bar) return;
			bar.style.display='flex';
			var input=document.getElementById('__ht_findInput');
			try{
				var sel='';
				try{
					var aw=__ht_findGetActiveWin();
					if(aw.getSelection) sel=aw.getSelection().toString();
					if(!sel && window.getSelection) sel=window.getSelection().toString();
				}catch(e){}
				if(sel) {
					sel=sel.trim().split('\n')[0].substring(0,120);
					if(sel) input.value=sel;
				}
			}catch(e){}
			input.focus();
			input.select();
			__ht_findDoSearch();
			if(__ht_findMatches.length>0){
				__ht_findIndex=-1;
				__ht_findNext(true);
			}
		}
		function __ht_findClose(){
			var bar=document.getElementById('__ht_findBar');
			if(bar) bar.style.display='none';
			__ht_findClear();
			__ht_findMatches=[];
			__ht_findIndex=-1;
			__ht_findUpdateCount('');
		}
		function __ht_findAttachToDoc(doc){
			try{
				if(!doc||doc.__ht_findAttached) return;
				doc.__ht_findAttached=true;
				try{
					if(doc && doc.createElement && !doc.getElementById('__ht_find_style')){
						var fss=doc.createElement('style');
						fss.id='__ht_find_style';
						fss.textContent='mark.__ht_find_mark{background:#ffcc80;border-radius:2px}mark.__ht_find_mark_current{background:#ff9800;outline:1px solid #e65100}';
						var target=doc.documentElement||doc.head||doc.body;
						if(target) target.appendChild(fss);
						else doc.addEventListener('DOMContentLoaded', function(){ try{ (doc.documentElement||doc.head).appendChild(fss); }catch(e){} });
					}
				}catch(e){}
				doc.addEventListener('keydown', function(e){
					if(__htIsQuitKey(e)){
						e.preventDefault();
						e.stopPropagation();
						try{
							if(window.top && window.top!==window && typeof window.top.__htQuitViewer==='function') window.top.__htQuitViewer();
							else __htQuitViewer();
						}catch(ex){ try{ __htQuitViewer(); }catch(e2){} }
						return;
					}
					if((e.ctrlKey||e.metaKey) && e.key.toLowerCase()==='w'){
						e.preventDefault();
						try{
							var topWin=window.top||window;
							if(topWin && typeof topWin.closeTab==='function' && typeof topWin.active!=='undefined' && topWin.active!==0){
								topWin.closeTab(topWin.active);
							} else if(typeof active!=='undefined' && active!==0 && typeof closeTab==='function'){
								closeTab(active);
							}
						}catch(ex){}
						return;
					}
					if((e.ctrlKey||e.metaKey) && e.key.toLowerCase()==='f'){
						e.preventDefault();
						__ht_findOpen();
					} else if(e.key==='Escape'){
						var bar=document.getElementById('__ht_findBar');
						if(bar && bar.style.display!=='none' && bar.style.display!==''){
							e.preventDefault();
							__ht_findClose();
						}
					} else if(e.key==='F3'){
						var bar=document.getElementById('__ht_findBar');
						if(bar && bar.style.display!=='none' && bar.style.display!==''){
							e.preventDefault();
							if(e.shiftKey) __ht_findPrev(); else __ht_findNext(false);
						}
					}
				});
			}catch(e){}
		}
		// create find bar UI and style
		(function(){
			try{
				var fs=document.createElement('style');
				fs.id='__ht_find_style';
				fs.textContent='#__ht_findBar{position:fixed;top:'+BAR_H+'px;right:12px;display:none;align-items:center;gap:6px;padding:6px 8px;background:#fff;border:1px solid #999;border-radius:4px;box-shadow:0 2px 8px rgba(0,0,0,0.2);z-index:2147483647;font:13px/1.4 sans-serif;}'+
				'#__ht_findBar.open{display:flex}'+
				'#__ht_findBar input{width:200px;padding:4px 6px;border:1px solid #ccc;border-radius:3px;font:13px/1.4 monospace;outline:none;min-width:100px;}'+
				'#__ht_findBar input:focus{border-color:#4fc3f7}'+
				'#__ht_findBar .scount{color:#666;font-size:12px;white-space:nowrap;min-width:50px;text-align:center}'+
				'#__ht_findBar button{padding:2px 8px;border:1px solid #ccc;background:#f5f5f5;color:#333;border-radius:3px;cursor:pointer;font:12px/1.4 sans-serif;white-space:nowrap}'+
				'#__ht_findBar button:hover{background:#e0e0e0}'+
				'#__ht_findBar .sclose{font-size:18px;line-height:1;padding:0 4px;color:#999;cursor:pointer;border:none;background:transparent}'+
				'#__ht_findBar .sclose:hover{color:#c00}'+
				'mark.__ht_find_mark{background:#ffcc80;border-radius:2px}'+
				'mark.__ht_find_mark_current{background:#ff9800;outline:1px solid #e65100}';
				document.documentElement.appendChild(fs);
			}catch(e){}
			try{
				var bar=document.createElement('div');
				bar.id='__ht_findBar';
				bar.style.display='none';
				bar.innerHTML='<input type="text" id="__ht_findInput" placeholder="'+l.findPh+'" /><span class="scount" id="__ht_findCount"></span><button id="__ht_findPrev" title="'+l.findPrevT+'">\u25B2</button><button id="__ht_findNext" title="'+l.findNextT+'">\u25BC</button><span class="sclose" id="__ht_findClose" title="'+l.closeLabel+'">\u00D7</span>';
				document.documentElement.appendChild(bar);
				var inp=document.getElementById('__ht_findInput');
				if(inp){
					inp.addEventListener('input', function(){
						__ht_findDoSearch();
						if(__ht_findMatches.length>0){
							__ht_findIndex=-1;
							__ht_findNext(true);
						}
					});
					inp.addEventListener('keydown', function(e){
						if(e.key==='Enter'){
							e.preventDefault();
							if(e.shiftKey) __ht_findPrev(); else __ht_findNext(false);
						} else if(e.key==='Escape'){
							e.preventDefault();
							__ht_findClose();
						}
					});
				}
				var prev=document.getElementById('__ht_findPrev');
				if(prev) prev.addEventListener('click', function(){__ht_findPrev();});
				var next=document.getElementById('__ht_findNext');
				if(next) next.addEventListener('click', function(){__ht_findNext(false);});
				var close=document.getElementById('__ht_findClose');
				if(close) close.addEventListener('click', function(){__ht_findClose();});
			}catch(e){}
			try{
				document.addEventListener('keydown', function(e){
					if((e.ctrlKey||e.metaKey) && e.key.toLowerCase()==='w'){
						e.preventDefault();
						if(typeof active!=='undefined' && active!==0 && typeof closeTab==='function'){
							closeTab(active);
						}
						return;
					}
					if((e.ctrlKey||e.metaKey) && e.key.toLowerCase()==='f'){
						e.preventDefault();
						__ht_findOpen();
					} else if(e.key==='Escape'){
						var bar=document.getElementById('__ht_findBar');
						if(bar && bar.style.display!=='none' && bar.style.display!==''){
							e.preventDefault();
							__ht_findClose();
						}
					} else if(e.key==='F3'){
						var bar=document.getElementById('__ht_findBar');
						if(bar && bar.style.display!=='none' && bar.style.display!==''){
							e.preventDefault();
							if(e.shiftKey) __ht_findPrev(); else __ht_findNext(false);
						}
					}
				});
			}catch(e){}
			try{
				var __origSelTab=selTab;
				selTab=function(idx){
					var prevDoc=null;
					var prevBarVisible=false;
					try{ prevDoc=__ht_findGetActiveDoc(); }catch(e){}
					try{ var _b=document.getElementById('__ht_findBar'); prevBarVisible=_b && _b.style.display!=='none' && _b.style.display!==''; }catch(e){}
					__origSelTab(idx);
					try{
						if(prevBarVisible){
							if(prevDoc) __ht_findClear(prevDoc); else __ht_findClear();
							__ht_findMatches=[];
							__ht_findIndex=-1;
							setTimeout(function(){
								try{__ht_findDoSearch(); if(__ht_findMatches.length>0){__ht_findIndex=-1;__ht_findNext(true);}}catch(e){}
							},120);
						}
						try{__ht_findAttachToDoc(__ht_findGetActiveDoc());}catch(e){}
					}catch(e){}
				};
			}catch(e){}
			try{
				var __origOpenTab=openTab;
				openTab=function(url){
					var res=__origOpenTab(url);
					try{
						var idx=cnt-1;
						var rec=tabs[idx];
						if(rec && rec.iframe){
							rec.iframe.addEventListener('load', function(){
								try{__ht_findAttachToDoc(rec.iframe.contentDocument||rec.iframe.contentWindow.document);}catch(e){}
								try{
									var bar=document.getElementById('__ht_findBar');
									if(bar && bar.style.display!=='none' && bar.style.display!==''){
										var aeDoc=__ht_findGetActiveDoc();
										if(aeDoc===rec.iframe.contentDocument){
											setTimeout(function(){__ht_findDoSearch(); if(__ht_findMatches.length>0){__ht_findIndex=-1;__ht_findNext(true);}},100);
										}
									}
								}catch(e){}
							});
						}
					}catch(e){}
					return res;
				};
			}catch(e){}
			try{
				setInterval(function(){
					try{
						for(var k in tabs){
							var r=tabs[k];
							if(r && r.iframe){
								try{
									var d=r.iframe.contentDocument||r.iframe.contentWindow.document;
									if(d && !d.__ht_findAttached) __ht_findAttachToDoc(d);
								}catch(e){}
							}
						}
					}catch(e){}
				},800);
			}catch(e){}
		})();
		try{
			// aliases to match editor's find API (editor.html) - live accessors so reassigns stay in sync
			try{
				Object.defineProperty(window, 'searchMatches', {
					get: function(){ return __ht_findMatches; },
					set: function(v){ __ht_findMatches=v; },
					configurable: true
				});
				Object.defineProperty(window, 'searchIndex', {
					get: function(){ return __ht_findIndex; },
					set: function(v){ __ht_findIndex=v; },
					configurable: true
				});
			}catch(e){
				window.searchMatches = __ht_findMatches;
				window.searchIndex = __ht_findIndex;
			}
			window.openSearch = __ht_findOpen;
			window.closeSearch = __ht_findClose;
			window.doSearch = __ht_findDoSearch;
			window.searchNext = __ht_findNext;
			window.searchPrev = __ht_findPrev;
			window.searchKeydown = function(e){ if(e.key==='Enter'){ e.preventDefault(); if(e.shiftKey) __ht_findPrev(); else __ht_findNext(false);} else if(e.key==='Escape'){ __ht_findClose(); } };
			window.updateSearchHighlight = __ht_findDoSearch;
			// editor parity: (e.ctrlKey||e.metaKey)&&e.key==='f' triggers openSearch, like src/editor and editor.html
			window.syncSearchScroll = function(){};
		}catch(e){}


	}
	addBar();
	try{
		try{ if(sessionStorage.getItem('__ht_splashShown')) return; }catch(e){}
		try{ sessionStorage.setItem('__ht_splashShown','1'); }catch(e){}
		var _splash=document.createElement('div');
		_splash.id='__ht_splash';
		_splash.style.cssText='position:fixed;top:0;left:0;right:0;bottom:0;background:#fff;display:flex;flex-direction:column;justify-content:center;align-items:center;z-index:2147483647;transition:opacity 0.5s;';
		var _stitle=document.createElement('h1');
		_stitle.textContent='History Tracers';
		_stitle.style.cssText='color:#000;font-size:clamp(32px,8vw,96px);font-weight:bold;letter-spacing:2px;margin:0;font-family:verdana,arial,helvetica;';
		_splash.appendChild(_stitle);
		var _sub=document.createElement('p');
		_sub.style.cssText='color:#555;font-size:16px;margin:16px 0 0;font-family:verdana,arial,helvetica;text-align:center;';
		_sub.textContent='Explore, learn, and share knowledge across disciplines.';
		_splash.appendChild(_sub);
		var _sub2=document.createElement('p');
		_sub2.style.cssText='color:#555;font-size:16px;margin:8px 0 0;font-family:verdana,arial,helvetica;text-align:center;';
		_sub2.textContent='Explora, aprende y comparte conocimiento entre disciplinas.';
		_splash.appendChild(_sub2);
		var _sub3=document.createElement('p');
		_sub3.style.cssText='color:#555;font-size:16px;margin:8px 0 0;font-family:verdana,arial,helvetica;text-align:center;';
		_sub3.textContent='Explore, aprenda e compartilhe conhecimento entre disciplinas.';
		_splash.appendChild(_sub3);
		document.documentElement.appendChild(_splash);
		setTimeout(function(){
			_splash.style.opacity='0';
			setTimeout(function(){try{_splash.remove()}catch(e){}},500);
		},2000);
	}catch(e){}
})();
`
