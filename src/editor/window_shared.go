// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"sync"
	"time"
)

var (
	closeReqMu      sync.Mutex
	lastCloseReq    time.Time
	closeInProgress bool
)

// allowCloseRequest reports whether a close request (Exit menu, Alt+F4,
// Ctrl+Q, window close button) should start the close flow. Alt+F4 can arrive both
// as a key event in the page and as a native close message; requests within
// one second of the previous one are ignored so the unsaved-changes dialog
// is not shown twice. Once a flow has started, all further requests are
// refused until it finishes or is cancelled, so a pending prompt is never
// stacked with a second one.
func allowCloseRequest() bool {
	closeReqMu.Lock()
	defer closeReqMu.Unlock()
	if closeInProgress {
		return false
	}
	now := time.Now()
	if !lastCloseReq.IsZero() && now.Sub(lastCloseReq) < time.Second {
		return false
	}
	closeInProgress = true
	lastCloseReq = now
	return true
}

// cancelCloseRequest clears an in-progress close flow after the user cancels
// a prompt or a save fails. Without this, the remaining one-second interval
// (or the in-progress flag itself) would silently swallow a later request.
func cancelCloseRequest() {
	closeReqMu.Lock()
	defer closeReqMu.Unlock()
	closeInProgress = false
	lastCloseReq = time.Time{}
}

var welcomePage = `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>HistoryTracers Editor</title></head>
<body style="margin:0;font-family:verdana,arial,helvetica;display:flex;justify-content:center;align-items:center;height:100vh;background:#f0f0f0">
<div style="text-align:center;padding:40px;background:#fff;border-radius:12px;box-shadow:0 4px 20px rgba(0,0,0,0.15)">
<h2>HistoryTracers Editor</h2>
<p id="msg">No content directory was found.</p>
<p><button onclick="closeWin()" style="padding:10px 24px;font-size:1em;cursor:pointer;border-radius:6px;border:1px solid #999;background:#e8e8e8">Close</button></p>
</div>
<script>
var loc=window.__ht_lang||navigator.language||'en-US';
var L={'pt-BR':{msg:'Diret\u00f3rio de conte\u00fado n\u00e3o encontrado.',close:'Fechar'},'es-ES':{msg:'No se encontr\u00f3 el directorio de contenido.',close:'Cerrar'}};
var l=L[loc]||L[loc.substring(0,2)]||{msg:'No content directory was found.',close:'Close'};
document.getElementById('msg').textContent=l.msg;
document.querySelector('button').textContent=l.close;
function closeWin(){closeWindow()}
</script>
</body>
</html>`

var editorBarJS = `
(function(){
	(function(){
		try{var _ht_ss=sessionStorage.__ht_token;if(_ht_ss)window.__ht_token=_ht_ss}catch(e){}
		try{sessionStorage.__ht_token=window.__ht_token}catch(e){}
		if(window.__ht_dev||window.location.pathname==='/api/dev/page')return;
		window.__ht_dev=true;
		var _ce=console.error;
		console.error=function(){
			try{_ce.apply(console,arguments);var msg=Array.prototype.join.call(arguments,' ');fetch('/api/dev/log',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','X-HT-Token':_htToken()},body:'type=error&message='+encodeURIComponent(msg)+'&url='+encodeURIComponent(window.location.href)+'&time='+Date.now()})}catch(e){}
		};
		window.addEventListener('error',function(e){
			try{fetch('/api/dev/log',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','X-HT-Token':_htToken()},body:'type=error&message='+encodeURIComponent(String(e.message||e.error||''))+'&url='+encodeURIComponent(window.location.href)+'&time='+Date.now()})}catch(ex){}
		});
		window.addEventListener('unhandledrejection',function(e){
			try{var msg=e.reason&&e.reason.message||String(e.reason||'');fetch('/api/dev/log',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','X-HT-Token':_htToken()},body:'type=error&message='+encodeURIComponent(msg)+'&url='+encodeURIComponent(window.location.href)+'&time='+Date.now()})}catch(ex){}
		});
		function _htToken(){var t=window.__ht_token;if(!t)try{t=parent.__ht_token}catch(e){}if(!t)try{t=sessionStorage.__ht_token}catch(e){}return t||''}
		function _htSetToken(v){window.__ht_token=v;try{sessionStorage.__ht_token=v}catch(e){}try{if(parent&&parent.__ht_token!==undefined)parent.__ht_token=v}catch(e){}}
		var _of=window.fetch;
		window.fetch=function(){
			var a=arguments,url=a[0] instanceof Request?a[0].url:String(a[0]);
			if(url.indexOf('/api/dev/')>=0)return _of.apply(this,a);
			var m=a[1]&&a[1].method?a[1].method:'GET',st=Date.now(),tk=_htToken();
			if(m==='POST'&&typeof url==='string'&&url.indexOf('/api/')===0&&tk){
				if(!a[1])a[1]={};
				if(!a[1].headers)a[1].headers={};
				a[1].headers['X-HT-Token']=tk;
			}
			return _of.apply(this,a).then(function(r){
				try{var nt=r.headers.get('X-HT-Next-Token');if(nt)_htSetToken(nt)}catch(e){}
				try{fetch('/api/dev/log',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','X-HT-Token':_htToken()},body:'type=network&url='+encodeURIComponent(url)+'&method='+encodeURIComponent(m)+'&status='+r.status+'&duration='+(Date.now()-st)+'&time='+st})}catch(e){}
				return r;
			}).catch(function(err){
				try{fetch('/api/dev/log',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','X-HT-Token':_htToken()},body:'type=network&url='+encodeURIComponent(url)+'&method='+encodeURIComponent(m)+'&status=0&duration='+(Date.now()-st)+'&message='+encodeURIComponent(err.message)+'&time='+st})}catch(e){}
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
					try{if(su&&su.indexOf('/api/dev/')<0)fetch('/api/dev/log',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','X-HT-Token':_htToken()},body:'type=network&url='+encodeURIComponent(su)+'&method='+encodeURIComponent(sm||'GET')+'&status='+(x.status||0)+'&duration='+(Date.now()-st)+'&time='+st})}catch(e){}
				});
				return _sd.apply(x,arguments);
			};
			return x;
		};
	})();
	// Alt+F4 is normally handled by the window manager, but in environments
	// without that binding (kiosk sessions, bare X servers) the key reaches the
	// web view and the editor would stay open; Ctrl+Q is the usual "quit
	// application" shortcut and is never handled by the window manager.
	// For both, request the normal close flow
	// instead (closeWindow -> onCloseRequested), which still asks about
	// unsaved tabs, like the Exit menu item.
	(function(){
		function quit(){
			var t=window;
			try{if(window.top&&typeof window.top.closeWindow==='function')t=window.top}catch(e){}
			// A close flow with a pending prompt is already in progress; do
			// not start another one. The flag is set by the page's close flow
			// and cleared on cancellation or a failed save.
			try{if(t.__ht_close_pending)return}catch(e){}
			try{if(typeof t.closeWindow==='function'){t.closeWindow();return}}catch(e){}
			try{if(typeof closeWindow==='function')closeWindow()}catch(e){}
		}
		// Alt+F4, or Ctrl+Q without other modifiers. e.code is not used for
		// Q: it names the physical key, which is "A" on AZERTY layouts.
		function isQuitKey(e){
			if(!e)return false;
			if(e.altKey&&(e.key==='F4'||e.keyCode===115))return true;
			return !!(e.ctrlKey&&!e.altKey&&!e.shiftKey&&!e.metaKey&&(e.key==='q'||e.key==='Q'||e.keyCode===81));
		}
		function onKey(e){
			if(isQuitKey(e)){e.preventDefault();e.stopPropagation();quit()}
		}
		function attach(doc){
			try{
				if(!doc||doc.__ht_altf4)return;
				doc.__ht_altf4=true;
				doc.addEventListener('keydown',onKey,true);
			}catch(e){}
		}
		attach(document);
		// Same-origin iframes (configuration, viewer preview, Dev panel) keep
		// their own keydown events: attach to each one whenever it loads.
		// load does not bubble, so listen in the capture phase.
		try{
			document.addEventListener('load',function(e){
				var f=e.target;
				if(!f||f.tagName!=='IFRAME')return;
				try{attach(f.contentDocument||(f.contentWindow&&f.contentWindow.document))}catch(ex){}
			},true);
		}catch(e){}
	})();
	if(window!==window.top)return;
	window.onCloseRequested=window.onCloseRequested||function(){finalizeClose()};
	function addBar(){
		if(!document.documentElement||!document.body){setTimeout(addBar,1);return}
		if(document.getElementById('__ht_addr'))return;
		if(document.getElementById('toolbar'))return;
		var ADDR_H=32;
		var loc='';
		try{var _lu2=new URL(window.location.href);loc=_lu2.searchParams.get('lang')||''}catch(e){}
		if(!loc)loc=window.__ht_lang||navigator.language||'en-US';
		var L={};
L['pt-BR']={homeTitle:'P\u00e1gina inicial',menuTitle:'Menu',exitTitle:'Sair',devTitle:'Dev',debugTitle:'Depurador',editorTitle:'Editor',openTitle:'Abrir no Navegador',historicalTitle:'Hist\u00f3rico',noHistory:'(nenhum)'};
L['es-ES']={homeTitle:'P\u00e1gina de inicio',menuTitle:'Men\u00fa',exitTitle:'Salir',devTitle:'Dev',debugTitle:'Depurador',editorTitle:'Editor',openTitle:'Abrir en el Navegador',historicalTitle:'Historial',noHistory:'(ninguno)'};
L['en-US']={homeTitle:'Home page',menuTitle:'Menu',exitTitle:'Exit',devTitle:'Dev',debugTitle:'Debug',editorTitle:'Editor',openTitle:'Open in Browser',historicalTitle:'Historical',noHistory:'(none)'};
		var l=L[loc]||L[loc.substring(0,2)]||L['en-US'];
		var s=document.createElement('style');
		s.id='__ht_style';
		s.textContent='.top-bar-right{top:36px!important}.top-bar-left{margin-top:36px!important}.side-bar{top:32px!important}.hamburger{top:36px!important}';
		document.documentElement.appendChild(s);
		var b=document.createElement('div');
		b.id='__ht_addr';
		b.style.cssText='position:fixed;top:0;left:0;right:0;height:'+ADDR_H+'px;background:#263238;border-bottom:1px solid #444;z-index:2147483647;display:flex;align-items:center;padding:0 8px;font:13px/1 sans-serif;overflow:hidden;color:#eceff1;';
		var title=document.createElement('span');
		title.textContent='Editor';
		title.style.cssText='font-weight:bold;margin-right:12px;color:#80cbc4;';
		b.appendChild(title);
		var u=document.createElement('input');
		u.id='__ht_url';
		u.type='text';
		u.readOnly=true;
		u.value=window.location.href;
		u.style.cssText='flex:1;min-width:0;border:none;padding:0 6px;font:12px/1 monospace;background:transparent;color:#eceff1;outline:none;text-overflow:ellipsis;overflow:hidden;';
		b.appendChild(u);
		var openBtn=document.createElement('button');
		openBtn.textContent='\u2197';
		openBtn.title=l.openTitle;
		openBtn.style.cssText='border:none;background:transparent;cursor:pointer;font:18px/1 monospace;padding:0 6px;color:#80cbc4;';
		openBtn.onclick=function(){fetch('/api/open/external?url='+encodeURIComponent(window.location.href))};
		b.appendChild(openBtn);
		var menuBtn=document.createElement('button');
		menuBtn.id='__ht_menu_btn';
		menuBtn.textContent='\u22EE';
		menuBtn.title=l.menuTitle;
		menuBtn.style.cssText='border:none;background:transparent;cursor:pointer;font:bold 20px/1 monospace;padding:0 8px;color:#eceff1;margin-left:4px;';
		b.appendChild(menuBtn);
		var _el=[menuBtn];
		var menuDrop=document.createElement('div');
		menuDrop.id='__ht_menu_drop';
		menuDrop.style.cssText='position:fixed;display:none;background:#37474f;border:1px solid #555;border-radius:4px;box-shadow:0 2px 8px rgba(0,0,0,0.3);z-index:2147483647;min-width:140px;right:4px;padding:4px 0;';
		document.documentElement.appendChild(menuDrop);
		menuBtn.onclick=function(e){
			e.stopPropagation();
			var r=menuBtn.getBoundingClientRect();
			menuDrop.style.top=(r.bottom+2)+'px';
			menuDrop.style.display=(menuDrop.style.display=='none'||menuDrop.style.display=='')?'block':'none';
		};
		document.addEventListener('click',function(){menuDrop.style.display='none'});
		menuDrop.onclick=function(e){e.stopPropagation()};
		function addMenuItem(id,label){
			var item=document.createElement('a');
			item.id=id;
			item.href='#';
			item.textContent=label;
			item.style.cssText='display:block;padding:8px 16px;text-decoration:none;color:#eceff1;font:13px/1.4 sans-serif;cursor:pointer;';
			item.onmouseover=function(){this.style.background='#455a64'};
			item.onmouseout=function(){this.style.background='transparent'};
			_el.push(item);
			menuDrop.appendChild(item);
			return item;
		}
		var dbg=addMenuItem('__ht_dbg_item',l.debugTitle);
		dbg.onclick=function(e){e.preventDefault();menuDrop.style.display='none';toggleDevPanel()};
		var sep=document.createElement('div');
		sep.style.cssText='height:1px;background:#555;margin:4px 0;';
		menuDrop.appendChild(sep);
		var exit=addMenuItem('__ht_exit_item',l.exitTitle);
		exit.onclick=function(e){e.preventDefault();menuDrop.style.display='none';closeWindow()};
		// Historical section
		var histSep=document.createElement('div');
		histSep.style.cssText='height:1px;background:#555;margin:4px 0;';
		menuDrop.appendChild(histSep);
		var histHeader=document.createElement('div');
		histHeader.textContent=l.historicalTitle||'Historical';
		histHeader.style.cssText='display:block;padding:4px 16px 2px;color:#80cbc4;font:11px/1.4 sans-serif;text-transform:uppercase;letter-spacing:0.5px;';
		menuDrop.appendChild(histHeader);
		var histContainer=document.createElement('div');
		histContainer.id='__ht_hist_container';
		menuDrop.appendChild(histContainer);
		function isAllowedFile(path){
			var idx=path.lastIndexOf('.');
			if(idx<0)return false;
			var ext=path.substring(idx+1).toLowerCase();
			return ext==='html'||ext==='css'||ext==='js'||ext==='json'||ext==='md'||ext==='txt';
		}
		function loadHistory(){
			var container=document.getElementById('__ht_hist_container');
			if(!container)return;
			container.innerHTML='<div style="display:block;padding:4px 16px;color:#546e7a;font:11px/1.4 sans-serif">Loading...</div>';
			fetch('/api/editor/history').then(function(r){return r.json()}).then(function(history){
				container.innerHTML='';
				var allowed=[];
				for(var i=0;i<history.length;i++){
					if(isAllowedFile(history[i].path||history[i]))allowed.push(history[i]);
				}
				if(allowed.length===0){
					var empty=document.createElement('div');
					empty.textContent=l.noHistory||'(none)';
					empty.style.cssText='display:block;padding:6px 16px;color:#78909c;font:12px/1.4 sans-serif;font-style:italic;';
					container.appendChild(empty);
					return;
				}
				for(var i=0;i<allowed.length;i++){
					(function(entry){
						var path=entry.path||entry;
						var displayName=entry.displayName||path;
						var item=document.createElement('a');
						item.href='#';
						item.textContent=displayName;
						item.title=path;
						item.style.cssText='display:block;padding:4px 16px;text-decoration:none;color:#b0bec5;font:11px/1.4 monospace;cursor:pointer;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;';
						item.onmouseover=function(){this.style.background='#455a64'};
						item.onmouseout=function(){this.style.background='transparent'};
						item.onclick=function(e){
							e.preventDefault();
							menuDrop.style.display='none';
							if(typeof openFile==='function')openFile(path);
						};
						container.appendChild(item);
					})(allowed[i]);
				}
			}).catch(function(){
				container.innerHTML='<div style="display:block;padding:6px 16px;color:#f48771;font:11px/1.4 sans-serif">Error loading history</div>';
			});
		}
		menuBtn.onclick=function(e){
			e.stopPropagation();
			var r=menuBtn.getBoundingClientRect();
			menuDrop.style.top=(r.bottom+2)+'px';
			var isOpen=menuDrop.style.display==='none'||menuDrop.style.display==='';
			menuDrop.style.display=isOpen?'block':'none';
			if(isOpen)loadHistory();
		};
		document.documentElement.insertBefore(b,document.documentElement.firstChild);
		document.body.style.marginTop=ADDR_H+'px';
		function toggleDevPanel(){
			var dp=document.getElementById('__ht_dev_panel');
			if(dp){dp.style.display=dp.style.display==='none'?'':'none';return}
			dp=document.createElement('div');
			dp.id='__ht_dev_panel';
			dp.style.cssText='position:fixed;top:'+ADDR_H+'px;right:0;width:45%;bottom:0;background:#1e1e1e;border-left:2px solid #444;z-index:999999;display:flex;flex-direction:column;';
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
			fi.src=window.location.origin+'/api/dev/page';
			fi.style.cssText='flex:1;border:none;width:100%;';
			dp.appendChild(fi);
			document.documentElement.appendChild(dp);
		}
	}
	addBar();
	// --- Editor Find parity with viewer (Ctrl+F lowerCase, F3, Escape, selection prefill handled in editor.html) ---
	try{
		// attach to config/view iframes for find parity
		try{
			var _attachFrameFind=function(fr){
				try{
					if(!fr) return;
					fr.addEventListener('load', function(){
						try{
							var d=fr.contentDocument||fr.contentWindow.document;
							if(!d||d.__ht_findAttached) return;
							d.__ht_findAttached=true;
							d.addEventListener('keydown', function(ev){
								try{
									if((ev.ctrlKey||ev.metaKey) && ev.key && ev.key.toLowerCase()==='f'){ ev.preventDefault(); try{ parent.openSearch&&parent.openSearch(); }catch(ex){} }
									else if(ev.key==='F3'){ ev.preventDefault(); try{ if(ev.shiftKey) parent.searchPrev&&parent.searchPrev(); else parent.searchNext&&parent.searchNext(); }catch(ex){} }
									else if(ev.key==='Escape'){ try{ var _pb=parent.document.getElementById('searchBar'); if(_pb&&_pb.classList.contains('open')){ ev.preventDefault(); parent.closeSearch&&parent.closeSearch(); } }catch(ex){} }
								}catch(ex){}
							});
						}catch(ex){}
					});
				}catch(ex){}
			};
			_attachFrameFind(document.getElementById('configFrame'));
			_attachFrameFind(document.getElementById('viewFrame'));
		}catch(ex){}
		// aliases to match viewer find API
		try{
			window.__ht_findMatches = window.searchMatches;
			window.__ht_findIndex = window.searchIndex;
			window.__ht_findOpen = window.openSearch;
			window.__ht_findClose = window.closeSearch;
			window.__ht_findDoSearch = window.doSearch;
			window.__ht_findNext = window.searchNext;
			window.__ht_findPrev = window.searchPrev;
		}catch(ex){}
	}catch(e){}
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
		_sub.textContent='Create content that builds the future.';
		_splash.appendChild(_sub);
		var _sub2=document.createElement('p');
		_sub2.style.cssText='color:#555;font-size:16px;margin:8px 0 0;font-family:verdana,arial,helvetica;text-align:center;';
		_sub2.textContent='Crea contenido que construye el futuro.';
		_splash.appendChild(_sub2);
		var _sub3=document.createElement('p');
		_sub3.style.cssText='color:#555;font-size:16px;margin:8px 0 0;font-family:verdana,arial,helvetica;text-align:center;';
		_sub3.textContent='Crie conteúdo que constrói o futuro.';
		_splash.appendChild(_sub3);
		document.documentElement.appendChild(_splash);
		setTimeout(function(){
			_splash.style.opacity='0';
			setTimeout(function(){try{_splash.remove()}catch(e){}},500);
		},2000);
	}catch(e){}
})();
`
