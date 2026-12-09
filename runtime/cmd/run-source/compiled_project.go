package main

const compiledProjectVerifier = `elif sys.argv[7] in ('c-project','cpp-project','c-interactive','cpp-interactive'):
    import subprocess
    cpp = sys.argv[7] in ('cpp-project','cpp-interactive')
    ext = '.cpp' if cpp else '.c'
    tool = '/usr/bin/g++' if cpp else '/usr/bin/gcc'
    sources = ['/source/project/'+n for n in sorted(os.listdir('/source/project')) if n.endswith(ext)]
    result = subprocess.run([tool,'-std=c++17' if cpp else '-std=c11','-O0','-fdiagnostics-color=never',*sources,'-o','/tmp/program'], stdin=subprocess.DEVNULL, check=False)
    if result.returncode != 0: sys.exit(1)
    if sys.argv[7] in ('c-project','cpp-project'):
        with open('/source/stdin','rb') as f: os.dup2(f.fileno(),0)
    os.execv('/tmp/program',['program'])
`
