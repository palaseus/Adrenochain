#!/usr/bin/env python3
"""Minimal loopback-only, GET-only explorer for authoritative native information."""
import argparse,html,http.server,json,re,urllib.error,urllib.parse,urllib.request
def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--control',required=True);p.add_argument('--port',type=int,default=18090);a=p.parse_args()
    if not re.fullmatch(r'127\.0\.0\.1:[0-9]{1,5}',a.control):raise SystemExit('loopback native control required')
    def fetch(path):
        with urllib.request.urlopen('http://'+a.control+'/v1/'+path,timeout=10) as response:return json.load(response)
    class Handler(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            url=urllib.parse.urlsplit(self.path)
            if url.path!='/':self.send_error(404);return
            query=urllib.parse.parse_qs(url.query)
            try:
                state=fetch('diagnostic');view={k:state[k] for k in ['network','height','tip','difficulty','work','state_digest','outstanding','coinbase_paid','peer_count']}
                if query.get('tx'):
                    value=query['tx'][0]
                    if not re.fullmatch('[0-9a-f]{64}',value):raise ValueError('transaction hash must be 64 lowercase hex')
                    detail=fetch('transaction?hash='+value)
                elif query.get('block'):
                    value=query['block'][0]
                    if not re.fullmatch('(?:[0-9a-f]{64}|[0-9]{1,20})',value):raise ValueError('block needs height or 64 hex hash')
                    detail=fetch('block?'+('hash=' if len(value)==64 else 'height=')+value)
                else:detail=[fetch('block?height='+str(h)) for h in range(state['height'],max(-1,state['height']-8),-1)]
                body='''<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Adrenochain native inspection</title><style>body{font:16px system-ui;max-width:70rem;margin:3rem auto;padding:1rem;background:#f5f3ec;color:#222}pre{white-space:pre-wrap;overflow-wrap:anywhere;background:white;padding:1rem}input,button{font:inherit;padding:.5rem}form{margin:1rem 0}</style><h1>Native chain inspection</h1><p>Local node view. Read only. Confirmation depth is reversible. No separate index; each lookup reads native state. Successive requests may observe different tips.</p><form><label>Block height or hash <input name="block"></label><button>Inspect block</button></form><form><label>Transaction hash <input name="tx"></label><button>Inspect transaction</button></form><h2>Network and monetary state</h2><pre>'''+html.escape(json.dumps(view,indent=2))+'''</pre><h2>Native lookup / recent blocks</h2><pre>'''+html.escape(json.dumps(detail,indent=2))+'''</pre><p>Missing displaced transactions return native 404; they are never labeled confirmed. The diagnostic state digest is not a consensus state root.</p></html>'''
                raw=body.encode();self.send_response(200);self.send_header('Content-Type','text/html; charset=utf-8');self.send_header('Content-Length',str(len(raw)));self.send_header('Cache-Control','no-store');self.send_header('X-Content-Type-Options','nosniff');self.end_headers();self.wfile.write(raw)
            except (ValueError,OSError) as error:self.send_error(error.code if isinstance(error,urllib.error.HTTPError) else 400,str(error))
    http.server.ThreadingHTTPServer(('127.0.0.1',a.port),Handler).serve_forever()
if __name__=='__main__':main()
