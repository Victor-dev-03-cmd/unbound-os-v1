package main

type runtimeSample struct { ID, Name, Source string }

// Fixed trusted positive fixtures matching runtime/acceptance.py.
var runtimeSamples = []runtimeSample{
 {"python", "Python", "print(sum(range(1, 11)))\n"},
 {"quickjs", "JavaScript", "console.log(Array.from({length:10}, (_,i)=>i+1).reduce((a,b)=>a+b,0));\n"},
 {"tcc", "C", "#include <stdio.h>\nint main(void){int s=0;for(int i=1;i<=10;i++)s+=i;printf(\"%d\\n\",s);return 0;}\n"},
 {"cpp", "C++", "#include <iostream>\nint main(){int s=0;for(int i=1;i<=10;i++)s+=i;std::cout<<s<<\"\\n\";}\n"},
 {"typescript", "TypeScript", "const values: number[] = [10,20,25]; console.log(values.reduce((a,b)=>a+b,0));\n"},
 {"sql", "SQL", "CREATE TABLE scores(value INTEGER); INSERT INTO scores VALUES (10),(20),(25); SELECT SUM(value) FROM scores;\n"},
 {"rust", "Rust", "fn main(){let sum:i32=(1..=10).sum();println!(\"{}\",sum);}\n"},
 {"go", "Go", "package main\nimport \"fmt\"\nfunc main(){s:=0;for i:=1;i<=10;i++{s+=i};fmt.Println(s)}\n"},
 {"java", "Java", "public class Main {public static void main(String[] args){int s=0;for(int i=1;i<=10;i++)s+=i;System.out.println(s);}}\n"},
 {"php", "PHP", "<?php echo array_sum(range(1,10)), \"\\n\";\n"},
}

func findRuntimeSample(id string) (runtimeSample,bool) {
 for _,s:=range runtimeSamples {if s.ID==id{return s,true}}
 return runtimeSample{},false
}
