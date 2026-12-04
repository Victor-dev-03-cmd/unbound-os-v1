package main

// Use versioned distro CLI binaries rather than /etc/alternatives/php.
func phpTool() string {
 for _,tool:=range []string{"/usr/bin/php8.3","/usr/bin/php8.4","/usr/bin/php8.2","/usr/bin/php8.5"} {if installed(tool){return tool}}
 return "/usr/bin/php8.3"
}

const phpVerifier = `elif sys.argv[7] == 'php':
    tool = sys.argv[8]
    assert tool in ('/usr/bin/php8.3','/usr/bin/php8.4','/usr/bin/php8.2','/usr/bin/php8.5')
    os.execv(tool,[tool,'-n','-d','memory_limit=32M','-d','display_errors=stderr','-d','log_errors=0','-d','html_errors=0','-f','/source/main.php'])
`
