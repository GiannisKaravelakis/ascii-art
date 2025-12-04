# ASCII-art Analysis Document

## General Description

The main function of this program is to transform a given string input to its ASCII graphical representation and then output that representation to the console.

The program expects as arguments an optional flag and the input string. The flag decides the style of the ASCII representation and can have the values shadow, thinkertoy and standard. If the flag argument is missing, it defaults to the standard ASCII representation.

The files of the different styles are included with the program in the data folder.

Our input string must contain the following characters or else the program throws an error.

```
 !"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\]^_`abcdefghijklmnopqrstuvwxyz{|}~
```

## Examples of program usage

1. By running the following command in bash:

```
$ go run ./cmd "hello"
```

We will have the following output:

```
 _              _   _          
| |            | | | |         
| |__     ___  | | | |   ___   
|  _ \   / _ \ | | | |  / _ \  
| | | | |  __/ | | | | | (_) | 
|_| |_|  \___| |_| |_|  \___/  
                               
                               
```

2. By running the following command in bash:

```
$ go run ./cmd "HELLO"
```

We will have the following output:

```
 _    _   ______   _        _         ____   
| |  | | |  ____| | |      | |       / __ \  
| |__| | | |__    | |      | |      | |  | | 
|  __  | |  __|   | |      | |      | |  | | 
| |  | | | |____  | |____  | |____  | |__| | 
|_|  |_| |______| |______| |______|  \____/  
                                             
                                             
```

3. By running the following command in bash:

```
$ go run ./cmd "HeLlo HuMaN"
```

We will have the following output:

```
 _    _          _        _                 _    _           __  __           _   _  
| |  | |        | |      | |               | |  | |         |  \/  |         | \ | | 
| |__| |   ___  | |      | |   ___         | |__| |  _   _  | \  / |   __ _  |  \| | 
|  __  |  / _ \ | |      | |  / _ \        |  __  | | | | | | |\/| |  / _` | | . ` | 
| |  | | |  __/ | |____  | | | (_) |       | |  | | | |_| | | |  | | | (_| | | |\  | 
|_|  |_|  \___| |______| |_|  \___/        |_|  |_|  \__,_| |_|  |_|  \__,_| |_| \_| 
                                                                                     
                                                                                     
```

4. By running the following command in bash:

```
$ go run ./cmd "1Hello 2There"
```

We will have the following output:

```
     _    _          _   _                         _______   _                           
 _  | |  | |        | | | |                ____   |__   __| | |                          
/ | | |__| |   ___  | | | |   ___         |___ \     | |    | |__     ___   _ __    ___  
| | |  __  |  / _ \ | | | |  / _ \          __) |    | |    |  _ \   / _ \ | '__|  / _ \ 
| | | |  | | |  __/ | | | | | (_) |        / __/     | |    | | | | |  __/ | |    |  __/ 
|_| |_|  |_|  \___| |_| |_|  \___/        |_____|    |_|    |_| |_|  \___| |_|     \___| 
                                                                                         
                                                                                         
```

5. By running the following command in bash:

```
$ go run ./cmd "Hello\nThere"
```

We will have the following output:

```
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
 _______   _                           
|__   __| | |                          
   | |    | |__     ___   _ __    ___  
   | |    |  _ \   / _ \ | '__|  / _ \ 
   | |    | | | | |  __/ | |    |  __/ 
   |_|    |_| |_|  \___| |_|     \___| 
                                       
                                       
```

6. By running the following command in bash:

```
$ go run ./cmd "Hello\n\nThere"
```

We will have the following output:

```
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                

 _______   _                           
|__   __| | |                          
   | |    | |__     ___   _ __    ___  
   | |    |  _ \   / _ \ | '__|  / _ \ 
   | |    | | | | |  __/ | |    |  __/ 
   |_|    |_| |_|  \___| |_|     \___| 
                                       
                                       
```

7. By running the following command in bash:

```
$ go run ./cmd "{Hello & There #}"
```

We will have the following output:

```
   __  _    _          _   _                                _______   _                                    _  _    __    
  / / | |  | |        | | | |                 ___          |__   __| | |                                 _| || |_  \ \   
 | |  | |__| |   ___  | | | |   ___          ( _ )            | |    | |__     ___   _ __    ___        |_  __  _|  | |  
/ /   |  __  |  / _ \ | | | |  / _ \         / _ \/\          | |    |  _ \   / _ \ | '__|  / _ \        _| || |_    \ \ 
\ \   | |  | | |  __/ | | | | | (_) |       | (_>  <          | |    | | | | |  __/ | |    |  __/       |_  __  _|   / / 
 | |  |_|  |_|  \___| |_| |_|  \___/         \___/\/          |_|    |_| |_|  \___| |_|     \___|         |_||_|    | |  
  \_\                                                                                                              /_/   
                                                                                                                         
```

8. By running the following command in bash:

```
$ go run ./cmd 'hello There 1 to 2!'
```

We will have the following output:

```
 _              _   _                 _______   _                                            _                           _  
| |            | | | |               |__   __| | |                                 _        | |                  ____   | | 
| |__     ___  | | | |   ___            | |    | |__     ___   _ __    ___        / |       | |_    ___         |___ \  | | 
|  _ \   / _ \ | | | |  / _ \           | |    |  _ \   / _ \ | '__|  / _ \       | |       | __|  / _ \          __) | | | 
| | | | |  __/ | | | | | (_) |          | |    | | | | |  __/ | |    |  __/       | |       \ |_  | (_) |        / __/  |_| 
|_| |_|  \___| |_| |_|  \___/           |_|    |_| |_|  \___| |_|     \___|       |_|        \__|  \___/        |_____| (_) 
                                                                                                                            
                                                                                                                            
```

9. By running the following command in bash:

```
$ go run ./cmd "MaD3IrA&LiSboN"
```

We will have the following output:

```
 __  __           _____            _____                              _        _    _____   _               _   _  
|  \/  |         |  __ \   _____  |_   _|            /\       ___    | |      (_)  / ____| | |             | \ | | 
| \  / |   __ _  | |  | | |___ /    | |    _ __     /  \     ( _ )   | |       _  | (___   | |__     ___   |  \| | 
| |\/| |  / _` | | |  | |   |_ \    | |   | '__|   / /\ \    / _ \/\ | |      | |  \___ \  | '_ \   / _ \  | . ` | 
| |  | | | (_| | | |__| |  ___) |  _| |_  | |     / ____ \  | (_>  < | |____  | |  ____) | | |_) | | (_) | | |\  | 
|_|  |_|  \__,_| |_____/  |____/  |_____| |_|    /_/    \_\  \___/\/ |______| |_| |_____/  |_.__/   \___/  |_| \_| 
                                                                                                                   
                                                                                                                   
```

10. By running the following command in bash:

```
$ go run ./cmd "1a\"#FdwHywR&/()="
```

We will have the following output:

```
             _ _     _  _     ______       _              _    _                      _____                 __   __ __            
 _          ( | )  _| || |_  |  ____|     | |            | |  | |                    |  __ \    ___        / /  / / \ \   ______  
/ |   __ _   V V  |_  __  _| | |__      __| | __      __ | |__| |  _   _  __      __ | |__) |  ( _ )      / /  | |   | | |______| 
| |  / _` |        _| || |_  |  __|    / _` | \ \ /\ / / |  __  | | | | | \ \ /\ / / |  _  /   / _ \/\   / /   | |   | |  ______  
| | | (_| |       |_  __  _| | |      | (_| |  \ V  V /  | |  | | | |_| |  \ V  V /  | | \ \  | (_>  <  / /    | |   | | |______| 
|_|  \__,_|         |_||_|   |_|       \__,_|   \_/\_/   |_|  |_|  \__, |   \_/\_/   |_|  \_\  \___/\/ /_/     | |   | |          
                                                                   __/ /                                        \_\ /_/           
                                                                  |___/                                                           
```

11. By running the following command in bash:

```
$ go run ./cmd "{|}~"
```

We will have the following output:

```
   __  _  __     /\/| 
  / / | | \ \   |/\/  
 | |  | |  | |        
/ /   | |   \ \       
\ \   | |   / /       
 | |  | |  | |        
  \_\ | | /_/         
      |_|             
```

12. By running the following command in bash:

```
$ go run ./cmd "[\]^_ 'a"
```

We will have the following output:

```
 ___  __       ___   /\                  _          
|  _| \ \     |_  | |/\|                ( )         
| |    \ \      | |                     |/    __ _  
| |     \ \     | |                          / _` | 
| |      \ \    | |                         | (_| | 
| |_      \_\  _| |                          \__,_| 
|___|         |___|       ______                    
                         |______|                   
```

13. By running the following command in bash:

```
$ go run ./cmd "RGB"
```

We will have the following output:

```
 _____     _____   ____   
|  __ \   / ____| |  _ \  
| |__) | | |  __  | |_) | 
|  _  /  | | |_ | |  _ <  
| | \ \  | |__| | | |_) | 
|_|  \_\  \_____| |____/  
                          
                          
```

14. By running the following command in bash:

```
$ go run ./cmd ":;<=>?@"
```

We will have the following output:

```
           __          __     ___             
 _   _    / /  ______  \ \   |__ \     ____   
(_) (_)  / /  |______|  \ \     ) |   / __ \  
        < <    ______    > >   / /   / / _` | 
 _   _   \ \  |______|  / /   |_|   | | (_| | 
(_) ( )   \_\          /_/    (_)    \ \__,_| 
    |/                                \____/  
                                              
```

15. By running the following command in bash:

```
$ go run ./cmd '\!" #$%&'"'"'()*+,-./'
```

We will have the following output:

```
__       _   _ _           _  _      _    _   __           _    __ __       _                                   __ 
\ \     | | ( | )        _| || |_   | |  (_) / /   ___    ( )  / / \ \   /\| |/\     _                         / / 
 \ \    | |  V V        |_  __  _| / __)    / /   ( _ )   |/  | |   | |  \ ` ' /   _| |_       ______         / /  
  \ \   | |              _| || |_  \__ \   / /    / _ \/\     | |   | | |_     _| |_   _|     |______|       / /   
   \ \  |_|             |_  __  _| (   /  / / _  | (_>  <     | |   | |  / , . \    |_|    _            _   / /    
    \_\ (_)               |_||_|    |_|  /_/ (_)  \___/\/     | |   | |  \/|_|\/          ( )          (_) /_/     
                                                               \_\ /_/                    |/                       
                                                                                                                   
```

16. By running the following command in bash:

```
$ go run ./cmd "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
```

We will have the following output:

```
            ____     _____   _____    ______   ______    _____   _    _   _____        _   _  __  _        __  __   _   _    ____    _____     ____    _____     _____   _______   _    _  __      __ __          __ __   __ __     __  ______ 
    /\     |  _ \   / ____| |  __ \  |  ____| |  ____|  / ____| | |  | | |_   _|      | | | |/ / | |      |  \/  | | \ | |  / __ \  |  __ \   / __ \  |  __ \   / ____| |__   __| | |  | | \ \    / / \ \        / / \ \ / / \ \   / / |___  / 
   /  \    | |_) | | |      | |  | | | |__    | |__    | |  __  | |__| |   | |        | | | ' /  | |      | \  / | |  \| | | |  | | | |__) | | |  | | | |__) | | (___      | |    | |  | |  \ \  / /   \ \  /\  / /   \ V /   \ \_/ /     / /  
  / /\ \   |  _ <  | |      | |  | | |  __|   |  __|   | | |_ | |  __  |   | |    _   | | |  <   | |      | |\/| | | . ` | | |  | | |  ___/  | |  | | |  _  /   \___ \     | |    | |  | |   \ \/ /     \ \/  \/ /     > <     \   /     / /   
 / ____ \  | |_) | | |____  | |__| | | |____  | |      | |__| | | |  | |  _| |_  | |__| | | . \  | |____  | |  | | | |\  | | |__| | | |      | |__| | | | \ \   ____) |    | |    | |__| |    \  /       \  /\  /     / . \     | |     / /__  
/_/    \_\ |____/   \_____| |_____/  |______| |_|       \_____| |_|  |_| |_____|  \____/  |_|\_\ |______| |_|  |_| |_| \_|  \____/  |_|       \___\_\ |_|  \_\ |_____/     |_|     \____/      \/         \/  \/     /_/ \_\    |_|    /_____| 
                                                                                                                                                                                                                                               
                                                                                                                                                                                                                                               
```

17. By running the following command in bash:

```
$ go run ./cmd "abcdefghijklmnopqrstuvwxyz"
```

We will have the following output:

```
         _                  _           __           _       _     _          _                                                            _                                                    
        | |                | |         / _|         | |     (_)   (_)  _     | |                                                          | |                                                   
  __ _  | |__     ___    __| |   ___  | |_    __ _  | |__    _     _  | | _  | |  _ __ ___    _ __     ___    _ __     __ _   _ __   ___  | |_   _   _  __   __ __      __ __  __  _   _   ____ 
 / _` | | '_ \   / __|  / _` |  / _ \ |  _|  / _` | |  _ \  | |   | | | |/ / | | | '_ ` _ \  | '_ \   / _ \  | '_ \   / _` | | '__| / __| | __| | | | | \ \ / / \ \ /\ / / \ \/ / | | | | |_  / 
| (_| | | |_) | | (__  | (_| | |  __/ | |   | (_| | | | | | | |   | | |   <  | | | | | | | | | | | | | (_) | | |_) | | (_| | | |    \__ \ \ |_  | |_| |  \ V /   \ V  V /   >  <  | |_| |  / /  
 \__,_| |_.__/   \___|  \__,_|  \___| |_|    \__, | |_| |_| |_|   | | |_|\_\ |_| |_| |_| |_| |_| |_|  \___/  | .__/   \__, | |_|    |___/  \__|  \__,_|   \_/     \_/\_/   /_/\_\  \__, | /___| 
                                              __/ |              _/ |                                        | |         | |                                                       __/ /        
                                             |___/              |__/                                         |_|         |_|                                                      |___/         
```

18. By running the following command in bash:

```
$ go run ./cmd "AaBbCcDdEe"
```

We will have the following output:

```
                    ____    _        _____          _____        _   ______         
    /\             |  _ \  | |      / ____|        |  __ \      | | |  ____|        
   /  \      __ _  | |_) | | |__   | |        ___  | |  | |   __| | | |__      ___  
  / /\ \    / _` | |  _ <  | '_ \  | |       / __| | |  | |  / _` | |  __|    / _ \ 
 / ____ \  | (_| | | |_) | | |_) | | |____  | (__  | |__| | | (_| | | |____  |  __/ 
/_/    \_\  \__,_| |____/  |_.__/   \_____|  \___| |_____/   \__,_| |______|  \___| 
                                                                                    
                                                                                    
```

19. By running the following command in bash:

```
$ go run ./cmd "ab3 cd4ef"
```

We will have the following output:

```
         _                                _                    __  
        | |      _____                   | |  _  _            / _| 
  __ _  | |__   |___ /          ___    __| | | || |     ___  | |_  
 / _` | | '_ \    |_ \         / __|  / _` | | || |_   / _ \ |  _| 
| (_| | | |_) |  ___) |       | (__  | (_| | |__   _| |  __/ | |   
 \__,_| |_.__/  |____/         \___|  \__,_|    |_|    \___| |_|   
                                                                   
                                                                   
```

20. By running the following command in bash:

```
$ go run ./cmd "Hi#=&^"
```

We will have the following output:

```
 _    _   _     _  _                       /\  
| |  | | (_)  _| || |_   ______    ___    |/\| 
| |__| |  _  |_  __  _| |______|  ( _ )        
|  __  | | |  _| || |_   ______   / _ \/\      
| |  | | | | |_  __  _| |______| | (_>  <      
|_|  |_| |_|   |_||_|             \___/\/      
                                               
                                               
```

21. By running the following command in bash:

```
$ go run ./cmd 'Hi W0r\d !11 E?>'
```

We will have the following output:

```
 _    _   _        __          __                __           _         _                 ______   ___   __    
| |  | | (_)       \ \        / /   ___          \ \         | |       | |  _   _        |  ____| |__ \  \ \   
| |__| |  _         \ \  /\  / /   / _ \   _ __   \ \      __| |       | | / | / |       | |__       ) |  \ \  
|  __  | | |         \ \/  \/ /   | | | | | '__|   \ \    / _` |       | | | | | |       |  __|     / /    > > 
| |  | | | |          \  /\  /    | |_| | | |       \ \  | (_| |       |_| | | | |       | |____   |_|    / /  
|_|  |_| |_|           \/  \/      \___/  |_|        \_\  \__,_|       (_) |_| |_|       |______|  (_)   /_/   
                                                                                                               
                                                                                                               
```