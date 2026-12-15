// Benchmark / serveur Saxon-HE (Java) : le XSLT est compilé UNE fois (XsltExecutable),
// on ne mesure ensuite que l'exécution (parse de la facture + transformation SVRL).
//
// Compilation :  javac -cp Saxon-HE-12.5.jar SaxonBench.java
// Bench       :  java -cp Saxon-HE-12.5.jar:. SaxonBench bench rules.xslt 500 facture1.xml facture2.xml ...
// Serveur     :  java -cp Saxon-HE-12.5.jar:. SaxonBench serve rules.xslt 8089
//                puis : (cd ../bench-go && go run . -mode http -url http://127.0.0.1:8089/ ...)
// Plusieurs XSLT séparés par des virgules sont exécutés à la suite, ex.
// en16931.xslt,peppol.xslt pour une validation Peppol BIS 3 complète.
import com.sun.net.httpserver.HttpServer;
import java.io.ByteArrayInputStream;
import java.io.File;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.Executors;
import javax.xml.transform.stream.StreamSource;
import net.sf.saxon.s9api.DocumentBuilder;
import net.sf.saxon.s9api.Processor;
import net.sf.saxon.s9api.XPathCompiler;
import net.sf.saxon.s9api.XPathExecutable;
import net.sf.saxon.s9api.XPathSelector;
import net.sf.saxon.s9api.XdmDestination;
import net.sf.saxon.s9api.XdmItem;
import net.sf.saxon.s9api.XdmNode;
import net.sf.saxon.s9api.XsltExecutable;

public class SaxonBench {
    static final Processor PROC = new Processor(false);
    static final List<XsltExecutable> EXECS = new ArrayList<>();
    static XPathExecutable FAILED;

    static void compile(String xslts) throws Exception {
        for (String x : xslts.split(",")) {
            EXECS.add(PROC.newXsltCompiler().compile(new StreamSource(new File(x))));
        }
        XPathCompiler xpc = PROC.newXPathCompiler();
        xpc.declareNamespace("svrl", "http://purl.oclc.org/dsdl/svrl");
        FAILED = xpc.compile("//(svrl:failed-assert|svrl:successful-report)/@id/string()");
    }

    /** Parse + toutes les transformations ; renvoie les ids des assertions déclenchées. */
    static List<String> validate(byte[] xml) throws Exception {
        DocumentBuilder db = PROC.newDocumentBuilder();
        XdmNode doc = db.build(new StreamSource(new ByteArrayInputStream(xml)));
        List<String> ids = new ArrayList<>();
        for (XsltExecutable exe : EXECS) {
            XdmDestination dest = new XdmDestination();
            exe.load30().applyTemplates(doc, dest);
            XPathSelector sel = FAILED.load();
            sel.setContextItem(dest.getXdmNode());
            for (XdmItem it : sel) {
                ids.add(it.getStringValue());
            }
        }
        return ids;
    }

    public static void main(String[] args) throws Exception {
        if (args.length < 3) {
            System.err.println("usage: SaxonBench bench <xslt[,xslt]> <iterations> <files...> | serve <xslt[,xslt]> <port>");
            System.exit(2);
        }
        compile(args[1]);
        if (args[0].equals("bench")) {
            int iters = Integer.parseInt(args[2]);
            for (int f = 3; f < args.length; f++) {
                byte[] xml = Files.readAllBytes(Paths.get(args[f]));
                int sink = 0;
                for (int i = 0; i < Math.max(200, iters / 5); i++) sink += validate(xml).size(); // chauffe du JIT
                long t0 = System.nanoTime();
                for (int i = 0; i < iters; i++) sink += validate(xml).size();
                double us = (System.nanoTime() - t0) / 1e3 / iters;
                System.out.printf("{\"file\":\"%s\",\"us_per_doc\":%.2f,\"_\":%d}%n", args[f], us, sink % 2);
            }
        } else {
            int port = Integer.parseInt(args[2]);
            HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", port), 256);
            server.setExecutor(Executors.newFixedThreadPool(Runtime.getRuntime().availableProcessors()));
            server.createContext("/", ex -> {
                byte[] out;
                int status;
                try (InputStream in = ex.getRequestBody()) {
                    List<String> ids = validate(in.readAllBytes());
                    StringBuilder sb = new StringBuilder("{\"errors\":[");
                    for (int i = 0; i < ids.size(); i++) {
                        sb.append(i > 0 ? "," : "").append('"').append(ids.get(i)).append('"');
                    }
                    out = sb.append("]}").toString().getBytes(StandardCharsets.UTF_8);
                    status = 200;
                } catch (Exception e) {
                    out = String.valueOf(e.getMessage()).getBytes(StandardCharsets.UTF_8);
                    status = 500;
                }
                ex.sendResponseHeaders(status, out.length);
                try (OutputStream os = ex.getResponseBody()) {
                    os.write(out);
                }
            });
            server.start();
            System.err.println("SaxonBench: écoute sur http://127.0.0.1:" + port + "/");
        }
    }
}
