# Header transformation plugin for traefik

This plugin allows changing on the fly, the header value of a request.

## How to dev

```bash
$ docker compose up
```

## How to use

### Install the plugin

Declare the plugin in the Traefik static configuration:

```yaml
# traefik.yml
experimental:
  plugins:
    htransformation:
      moduleName: github.com/tomMoulard/htransformation
      version: v0.4.1
```

### Configure the middleware

The middleware has one option, `Rules`: a list of rules.
Each item of the list is one rule, with the fields that this document
describes below.
Do not wrap the fields of a rule in a `Rule:` key, because the plugin then
reads an empty rule and fails with `invalid rule type`.

With the file provider (dynamic configuration):

```yaml
# dynamic.yml
http:
  middlewares:
    my-htransformation:
      plugin:
        htransformation:
          Rules:
            - Name: 'Set Cache-Control'
              Header: 'Cache-Control'
              Value: 'no-cache'
              Type: 'Set'
            - Name: 'Hide the server name'
              Header: 'Server'
              Type: 'Del'
              SetOnResponse: true
```

With Docker labels, the index in brackets is the position of the rule in the
list:

```yaml
labels:
  - "traefik.http.middlewares.my-htransformation.plugin.htransformation.Rules[0].Name=Set Cache-Control"
  - "traefik.http.middlewares.my-htransformation.plugin.htransformation.Rules[0].Header=Cache-Control"
  - "traefik.http.middlewares.my-htransformation.plugin.htransformation.Rules[0].Value=no-cache"
  - "traefik.http.middlewares.my-htransformation.plugin.htransformation.Rules[0].Type=Set"
  - "traefik.http.routers.my-router.middlewares=my-htransformation"
```

With the Kubernetes CRD provider:

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: my-htransformation
spec:
  plugin:
    htransformation:
      Rules:
        - Name: 'Set Cache-Control'
          Header: 'Cache-Control'
          Value: 'no-cache'
          Type: 'Set'
```

The key under `plugin` (here `htransformation`) is the plugin name that you
declare in the Traefik static configuration.

The file [`rules-htransformation.yaml`](rules-htransformation.yaml) contains a
longer example.

### Rule types

Each example below is one item of the `Rules` list.

To choose a Rule you have to fill the `Type` field with one of the following:

- 'Case'            : to change the case of header values
- 'Copy'            : to copy a header from the response to the request, or the other way
- 'Del'             : to Delete a header
- 'Join'            : to Join values on a header
- 'Rename'          : to rename a header
- 'RewriteValueRule': to rewrite header values
- 'Set'             : to Set a header

Each Rule can be named with the `Name` field.

Each Rule can also be configured to change headers on the request or the
response by using the `SetOnResponse` configuration.
If `SetOnResponse` is set to `true`, the header will be changed on the response.
Otherwise, it will be changed on the request.
Its default value is `false`.

`Copy` and `Del` rules can select headers with `HeaderMatch`:

- `Exact` (default): `Header` is the name of one header. The case does not matter.
- `Regexp`: `Header` is a regex, and the rule applies to every header with a matching name.
  The regex is case-sensitive and not anchored: `Cookie` also matches `Set-Cookie`.
  Header names are in the canonical form, such as `X-App-User`.

The other rules do not support `HeaderMatch`.
`Rename`, `RewriteValueRule` and `Case` always read `Header` as a regex, `Set` and `Join` as an exact name.

#### Rename

A Rule Rename needs two arguments.

- `Header`, the regex of the header you want to replace
- `Value`, the new header

```yaml
# Example Rename
- Name: 'Header rename'
  Header: 'Cache-Control'
  Value: 'NewHeader'
  Type: 'Rename'
```

```text
# Old header:
Cache-Control: gzip, deflate

# New header:
NewHeader: gzip, deflate
```

```yaml
- Name: 'Header Renaming'
  Header: 'X-Traefik-*'
  Value: 'X-Traefik-merged'
  Type: 'Rename'
```

```text
# Old header:
X-Traefik-uuid: 0
X-Traefik-date: mer. 21 oct. 2020 11:57:39 CEST
# New header:
X-Traefik-merged: 0 # A value from old headers
```

#### Set

A Set rule will either create or replace the header and value (if it already exists)

A rule Set need 2 arguments

- `Header`, the header you want to create
- `Value`, the value of the new header

```yaml
# Example 
- Name: 'Set Cache-Control'
  Header: 'Cache-Control'
  Value: 'Foo'
  Type: 'Set'
```

```text
# New header:
Cache-Control: Foo
```

To copy the value of another header, set `HeaderPrefix` and start `Value` with that prefix.
`Value: '^Host'` copies the request host.
If the source header is not on the request, the rule does nothing.

```yaml
# Example: copy X-Forwarded-For into X-Real-Ip
- Name: 'Set X-Real-Ip'
  Header: 'X-Real-Ip'
  HeaderPrefix: '^'
  Value: '^X-Forwarded-For'
  Type: 'Set'
```

To keep only the first IP address, add a `RewriteValueRule` after the `Set` rule:

```yaml
- Name: 'Keep the first IP in X-Real-Ip'
  Header: 'X-Real-Ip'
  Value: '^\s*([^,:\s]+).*$'
  ValueReplace: '$1'
  Type: 'RewriteValueRule'
```

```text
# Old header:
X-Forwarded-For: 62.123.23.32:63417, 172.22.0.4
# New headers:
X-Forwarded-For: 62.123.23.32:63417, 172.22.0.4
X-Real-Ip: 62.123.23.32
```

#### Delete

A rule Delete need one arguments

- `Header`, the header you want to delete

```yaml
# Example Del
- Name: 'Delete Cache-Control'
  Header: 'Cache-Control'
  Type: 'Del'
```

```yaml
# Example Del with a regex
- Name: 'Delete the app headers'
  Header: '^X-App-'
  HeaderMatch: 'Regexp'
  Type: 'Del'
```

On the request, a regex that matches `Host` also deletes the request host.

#### Copy

A Copy rule copies headers from the response to the request.
With `SetOnResponse: true`, it copies them from the request to the response.
The copied values replace the ones of the header with the same name.
If the source header does not exist, the rule does nothing.

It needs 1 argument

- `Header`, the header you want to copy

A Copy rule always runs on the response, in the order of the list with the other response rules.

For example, a service can add data to the Traefik access logs without sending it to the client:

```yaml
# Example Copy
- Name: 'Delete the client values'
  Header: '^X-App-'
  HeaderMatch: 'Regexp'
  Type: 'Del'
- Name: 'Log the service values'
  Header: '^X-App-'
  HeaderMatch: 'Regexp'
  Type: 'Copy'
- Name: 'Hide the service values from the client'
  Header: '^X-App-'
  HeaderMatch: 'Regexp'
  Type: 'Del'
  SetOnResponse: true
```

```text
# Response headers of the service:
X-App-User: 42
Content-Type: text/html

# Response headers that the client gets:
Content-Type: text/html

# Request headers in the access logs:
X-App-User: 42
```

Keep the first rule: without it, a client can send `X-App-User` and forge the logged value when the service does not return this header.

Traefik drops the request headers from the access logs by default.
Keep the ones you need in the static configuration:

```yaml
accessLog:
  format: json
  fields:
    headers:
      names:
        X-App-User: keep
```

#### Join

A Join rule will concatenate the values of the existing header with the new one. If the header doesn't exist, it'll do nothing

It needs 3 arguments
- `Header`, the header you want to join
- `Values`, a list of values to add to the existing header
- `Sep`, the separator you want to use

```yaml
# Example Join
- Name: 'Header join'
  Header: 'Cache-Control'
  Sep: ','
  Values:
    - 'Foo'
    - 'Bar'
  Type: 'Join'
```

```text
# Old header:
Cache-Control: gzip, deflate

# Joined header:
Cache-Control: gzip, deflate,Foo,Bar
```

You can reuse other header values in `Value` or one of the `Values` by setting an additional argument `HeaderPrefix`.
Example:

```yaml
# Example Usage
- Name: 'Header set'
  Header: 'X-Forwarded-For'
  HeaderPrefix: "^"
  Sep: ','
  Values:
      - 'Foo'
      - '^CF-Connecting-IP'
  Type: 'Join'
```

```text
# Old header:
X-Forwarded-For: 1.1.1.1
CF-Connecting-IP: 2.2.2.2
# New headers:
X-Forwarded-For: 1.1.1.1,Foo,2.2.2.2
CF-Connecting-IP: 2.2.2.2
```

#### RewriteValue Rule

A RewriteValue Rule will replace **all instances** of the matching pattern in the values of the headers identified by a matching regex with the provided value. This works for multiple matches within a single header value (e.g., values separated by semicolons).

It needs 2 arguments

- `Header`, the header or regex identifying the headers you want to change
- `Value`, the regex pattern to match in the header value
- `ValueReplace`, the replacement value (can use capture groups like `$1`). If it is empty, the rule removes the match.

```yaml
# Example RewriteValueRule
- Name: 'Header rewriteValue'
  Header: 'Foo'
  Value: 'X-(.*)'
  ValueReplace: 'Y-$1'
  Type: 'RewriteValueRule'
```

```text
# Old header:
Foo: X-Test

# Modified header:
Foo: Y-Test
```

##### Multiple matches in a single header value

```yaml
# Example RewriteValueRule with multiple matches
- Name: 'Header rewriteValue multiple'
  Header: 'Foo'
  Value: 'X-(\d+)-(\w+)'
  ValueReplace: 'Y-$2-$1'
  Type: 'RewriteValueRule'
```

```text
# Old header:
Foo: X-12-Test;X-34-Prod

# Modified header:
Foo: Y-Test-12;Y-Prod-34
```

#### Case

A Case rule will convert the values of the headers identified by a matching regex to lower or upper case.

It needs 2 arguments

- `Header`, the header or regex identifying the headers you want to change
- `Value`, the case to apply: `lower` or `upper`

```yaml
# Example Case
- Name: 'Header lower case'
  Header: 'X-Tenant'
  Value: 'lower'
  Type: 'Case'
```

```text
# Old header:
X-Tenant: ACME-Corp

# Modified header:
X-Tenant: acme-corp
```

The rule converts each character on its own, so `ß` stays `ß` in upper case.
If the `Header` regex matches `Host`, the rule also converts the request host.

### Middleware order and response headers

Traefik runs the middlewares of a router in the order of the list.
The first middleware gets the request first, and it gets the response last.
Thus, the first middleware in the list has the final say on the response headers.

If another middleware adds a response header, put this plugin before it in the list.
For example, to remove `X-Frame-Options` that a `headers` middleware adds:

```yaml
http:
  routers:
    my-router:
      middlewares:
        - htransformation # changes the response last
        - security-headers # adds X-Frame-Options
```

### Careful

The rules will be evaluated in the order of definition

```yaml
#Example
- Name: 'Header addition'
  Header: 'X-Custom-2'
  Value: 'True'
  Type: 'Set'
- Name: 'Header deletion'
  Header: 'X-Custom-2'
  Type: 'Del'
- Name: 'Header join'
  Header: 'X-Custom-2'
  Value: 'False'
  Type: 'Set'
```
Will set the header `X-Custom-2` to 'True', then delete it and set it again but with `False`

# Authors

| Tom Moulard | Clément David | Martin Huvelle | Alexandre Bossut-Lasry |
|-------------|---------------|----------------|------------------------|
|[![](img/gopher-tom_moulard.png)](https://tom.moulard.org)|[![](img/gopher-clement_david.png)](https://github.com/cledavid)|[![](img/gopher-martin_huvelle.png)](https://github.com/nitra-mfs)|[![](img/gopher-alexandre_bossut-lasry.png)](https://www.linkedin.com/in/alexandre-bossut-lasry/)|
