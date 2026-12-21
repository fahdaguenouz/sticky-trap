package main

import "html/template"

// The fake pages. html/template escapes anything taken from the request
// (like the username), so attackers can't inject HTML into our responses.

var homeTmpl = template.Must(template.New("home").Parse(`<!DOCTYPE html>
<html lang="en-US">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="generator" content="WordPress 6.6.2">
<title>Example Corp &#8211; Freight and warehousing</title>
<link rel="https://api.w.org/" href="/wp-json/">
<link rel="EditURI" type="application/rsd+xml" title="RSD" href="/xmlrpc.php?rsd">
<style>body{font-family:sans-serif;max-width:760px;margin:40px auto;color:#222}header{border-bottom:1px solid #ddd}footer{margin-top:60px;font-size:13px;color:#777}</style>
</head>
<body class="home blog">
<header><h1>Example Corp</h1><p>Freight and warehousing</p></header>
<main>
<article><h2>Our new Tangier warehouse is open</h2>
<p>We are happy to announce that our new 12,000 m&sup2; facility is now fully operational.</p></article>
<article><h2>Hello world!</h2>
<p>Welcome to WordPress. This is your first post. Edit or delete it, then start writing!</p></article>
</main>
<footer>Proudly powered by WordPress &middot; <a href="/wp-login.php">Log in</a></footer>
</body>
</html>
`))

var loginTmpl = template.Must(template.New("login").Parse(`<!DOCTYPE html>
<html lang="en-US">
<head>
<meta charset="UTF-8">
<title>Log In &lsaquo; Example Corp &#8212; WordPress</title>
<meta name="robots" content="max-image-preview:large, noindex, noarchive">
<style>
body{background:#f0f0f1;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;font-size:13px}
#login{width:320px;margin:8% auto 0}
h1 a{display:block;width:84px;height:84px;margin:0 auto 25px;background:#3858e9;border-radius:50%;text-indent:-9999px}
form{background:#fff;border:1px solid #c3c4c7;padding:26px 24px;box-shadow:0 1px 3px rgba(0,0,0,.04)}
label{display:block;margin-bottom:4px}
input[type=text],input[type=password]{width:100%;box-sizing:border-box;font-size:24px;padding:3px 5px;margin:2px 0 16px;border:1px solid #8c8f94;border-radius:4px}
.button{background:#2271b1;border:0;color:#fff;padding:0 12px;min-height:32px;border-radius:3px;float:right;cursor:pointer}
#login_error{background:#fff;border-left:4px solid #d63638;padding:12px;margin-bottom:20px;box-shadow:0 1px 1px rgba(0,0,0,.04)}
p.forget{clear:both;padding-top:16px}
</style>
</head>
<body class="login wp-core-ui">
<div id="login">
<h1><a href="https://wordpress.org/">Powered by WordPress</a></h1>
{{if eq .Error "empty"}}<div id="login_error"><strong>Error:</strong> The username field is empty.</div>{{end}}
{{if eq .Error "wrong"}}<div id="login_error"><strong>Error:</strong> The password you entered for the username <strong>{{.User}}</strong> is incorrect. <a href="/wp-login.php?action=lostpassword">Lost your password?</a></div>{{end}}
<form name="loginform" id="loginform" action="/wp-login.php" method="post">
<label for="user_login">Username or Email Address</label>
<input type="text" name="log" id="user_login" value="{{.User}}" autocomplete="username">
<label for="user_pass">Password</label>
<input type="password" name="pwd" id="user_pass" autocomplete="current-password">
<p><label><input name="rememberme" type="checkbox" value="forever"> Remember Me</label></p>
<input type="submit" name="wp-submit" class="button" value="Log In">
<input type="hidden" name="redirect_to" value="/wp-admin/">
<p class="forget"></p>
</form>
<p><a href="/wp-login.php?action=lostpassword">Lost your password?</a></p>
<p><a href="/">&larr; Go to Example Corp</a></p>
</div>
</body>
</html>
`))

var notFoundTmpl = template.Must(template.New("404").Parse(`<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL {{.Path}} was not found on this server.</p>
<hr>
<address>Apache/2.4.62 (Debian) Server at {{.Host}} Port 80</address>
</body></html>
`))

const xmlrpcFault = `<?xml version="1.0" encoding="UTF-8"?>
<methodResponse>
  <fault>
    <value>
      <struct>
        <member><name>faultCode</name><value><int>403</int></value></member>
        <member><name>faultString</name><value><string>Incorrect username or password.</string></value></member>
      </struct>
    </value>
  </fault>
</methodResponse>
`

// Bait for .env scanners. Every value is fake and unusable.
const fakeEnv = `APP_NAME=ExamplePortal
APP_ENV=production
APP_DEBUG=false
APP_URL=https://portal.example-corp.local

DB_CONNECTION=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=example_wp
DB_USERNAME=wp_example
DB_PASSWORD=Ex4mple!2024#change-me

MAIL_HOST=smtp.example-corp.local
MAIL_USERNAME=noreply@example-corp.local
MAIL_PASSWORD=Mailer#9921
`
